package financeimport

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"sort"
	"strings"
	"sync"
	"time"

	financeledger "github.com/icowan/cardbill/internal/pkg/financeledger"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/services/financestorage"
)

type ServiceOption func(*service)

func WithLimits(limits Limits) ServiceOption {
	return func(s *service) { s.limits = limits }
}

func WithStateStore(store StateStore) ServiceOption {
	return func(s *service) {
		if store != nil {
			s.state = store
		}
	}
}

func WithDuplicateChecker(checker DuplicateChecker) ServiceOption {
	return func(s *service) {
		if checker != nil {
			s.duplicates = checker
		}
	}
}

func WithRecognitionEnabled(enabled bool) ServiceOption {
	return func(s *service) { s.recognitionEnabled = enabled }
}

func WithClock(clock func() time.Time) ServiceOption {
	return func(s *service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

type service struct {
	repository         financeingestion.Repository
	storage            financestorage.Service
	resolver           BookResolver
	ledger             LedgerWriter
	recognition        RecognitionParser
	recognitionEnabled bool
	state              StateStore
	duplicates         DuplicateChecker
	limits             Limits
	clock              func() time.Time
	parser             *parser
	confirmMu          sync.Mutex
}

func NewService(
	repository financeingestion.Repository,
	storage financestorage.Service,
	resolver BookResolver,
	ledger LedgerWriter,
	recognition RecognitionParser,
	options ...ServiceOption,
) Service {
	return newService(repository, storage, resolver, ledger, recognition, options...)
}

func NewServiceWithError(
	repository financeingestion.Repository,
	storage financestorage.Service,
	resolver BookResolver,
	ledger LedgerWriter,
	recognition RecognitionParser,
	options ...ServiceOption,
) (Service, error) {
	service := newService(repository, storage, resolver, ledger, recognition, options...)
	if service.state == nil {
		return nil, ErrStateStoreNotConfigured
	}
	if service.duplicates == nil {
		return nil, ErrDuplicateCheckerNotConfigured
	}
	return service, nil
}

func newService(
	repository financeingestion.Repository,
	storage financestorage.Service,
	resolver BookResolver,
	ledger LedgerWriter,
	recognition RecognitionParser,
	options ...ServiceOption,
) *service {
	svc := &service{
		repository:         repository,
		storage:            storage,
		resolver:           resolver,
		ledger:             ledger,
		recognition:        recognition,
		recognitionEnabled: recognition != nil,
		state:              nil,
		duplicates:         nil,
		limits:             DefaultLimits(),
		clock:              func() time.Time { return time.Now().UTC() },
	}
	for _, option := range options {
		option(svc)
	}
	svc.parser = newParser(svc.limits)
	return svc
}

func New(
	repository financeingestion.Repository,
	storage financestorage.Service,
	resolver BookResolver,
	ledger LedgerWriter,
	recognition RecognitionParser,
	options ...ServiceOption,
) Service {
	return NewService(repository, storage, resolver, ledger, recognition, options...)
}

func (s *service) Create(ctx context.Context, accountID uint, bookPublicID string, request CreateRequest) (*JobResponse, error) {
	if accountID == 0 || strings.TrimSpace(bookPublicID) == "" || request.File == nil {
		return nil, ErrInvalidInput
	}
	if s.repository == nil || s.storage == nil || s.resolver == nil {
		return nil, errors.New("finance import storage is not configured")
	}
	if s.state == nil {
		return nil, ErrStateStoreNotConfigured
	}
	book, err := s.resolver.Resolve(ctx, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	mediaType, err := normalizeMIME(request.MIMEType)
	if err != nil {
		return nil, ErrUnsupportedFormat
	}
	source := normalizeSource(request.Source)
	if source != SourceAuto && source != SourceWeChat && source != SourceAlipay && source != SourceGeneric {
		return nil, ErrInvalidInput
	}
	if mediaType == "application/pdf" && (!s.recognitionEnabled || s.recognition == nil) {
		return nil, ErrFeatureUnavailable
	}
	if mediaType != "text/csv" && mediaType != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" && mediaType != "application/pdf" {
		return nil, ErrUnsupportedFormat
	}
	if closeable, ok := request.File.(io.Closer); ok {
		defer closeable.Close()
	}
	object, err := s.storage.Write(ctx, accountID, book.InternalID, mediaType, request.File)
	if err != nil {
		return nil, err
	}
	expiresAt := s.clock().Add(24 * time.Hour)
	metadata, err := s.repository.CreateObject(ctx, accountID, bookPublicID, financeingestion.ObjectInput{
		StorageKey: object.Key,
		MIMEType:   object.MIMEType,
		SizeBytes:  object.Size,
		SHA256:     object.SHA256,
		ExpiresAt:  &expiresAt,
	})
	if err != nil {
		_ = s.storage.Delete(ctx, accountID, book.InternalID, object.Key)
		return nil, err
	}
	job, err := s.repository.CreateJob(ctx, accountID, bookPublicID, financeingestion.CreateJobInput{
		Kind:       types.FinanceIngestionJobKindImport,
		StorageKey: object.Key,
		SHA256:     object.SHA256,
	})
	if err != nil {
		_ = s.repository.DeleteObject(ctx, accountID, bookPublicID, metadata.PublicID)
		_ = s.storage.Delete(ctx, accountID, book.InternalID, object.Key)
		return nil, err
	}
	state := JobState{
		Source:            source,
		MIMEType:          mediaType,
		SizeBytes:         object.Size,
		ObjectPublicID:    metadata.PublicID,
		Mapping:           request.Mapping,
		DefaultAccountID:  strings.TrimSpace(request.DefaultAccountID),
		DefaultCategoryID: strings.TrimSpace(request.DefaultCategoryID),
		SourceCurrency:    normalizeCurrency(request.SourceCurrency),
		Book:              book,
		Drafts:            make(map[string]DraftMetadata),
		ImportedDrafts:    make(map[string]string),
	}
	if state.Mapping.SourceCurrency == "" {
		state.Mapping.SourceCurrency = state.SourceCurrency
	}
	if state.Mapping.AmountUnit == "" {
		state.Mapping.AmountUnit = AmountUnitYuan
	}
	if err := s.state.Save(ctx, accountID, bookPublicID, job.PublicID, state); err != nil {
		_ = s.repository.CancelJob(ctx, accountID, bookPublicID, job.PublicID, s.clock())
		_ = s.repository.DeleteObject(ctx, accountID, bookPublicID, metadata.PublicID)
		_ = s.storage.Delete(ctx, accountID, book.InternalID, object.Key)
		return nil, err
	}
	return s.jobResponse(ctx, accountID, bookPublicID, job, state), nil
}

func (s *service) GetJob(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*JobResponse, error) {
	if _, err := s.resolveRead(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	job, state, err := s.loadImportJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	return s.jobResponse(ctx, accountID, bookPublicID, job, state), nil
}

func (s *service) Preview(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*PreviewResponse, error) {
	if _, err := s.resolveRead(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	job, state, err := s.loadImportJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	drafts, err := s.repository.ListDrafts(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, err
	}
	responseDrafts := make([]DraftResponse, 0, len(drafts))
	for _, draft := range drafts {
		responseDrafts = append(responseDrafts, draftResponse(draft, state.Drafts[draft.PublicID]))
	}
	stats := calculateStats(state, drafts)
	state.Stats = stats
	jobResponse := s.jobResponse(ctx, accountID, bookPublicID, job, state)
	return &PreviewResponse{
		Job:       *jobResponse,
		Drafts:    responseDrafts,
		RowErrors: append([]RowError(nil), state.RowErrors...),
		Stats:     stats,
	}, nil
}

func (s *service) UpdateMapping(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, request MappingRequest) (*PreviewResponse, error) {
	if _, err := s.resolveWrite(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	job, state, err := s.loadImportJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	if job.Status != types.FinanceIngestionJobStatusQueued {
		return nil, financeingestion.ErrInvalidState
	}
	if request.Source != "" {
		state.Source = normalizeSource(request.Source)
	}
	if state.Source == "" {
		state.Source = SourceAuto
	}
	state.DefaultAccountID = strings.TrimSpace(request.DefaultAccountID)
	state.DefaultCategoryID = strings.TrimSpace(request.DefaultCategoryID)
	state.SourceCurrency = normalizeCurrency(request.SourceCurrency)
	state.Mapping = request.Mapping
	if state.Mapping.SourceCurrency == "" {
		state.Mapping.SourceCurrency = state.SourceCurrency
	}
	if state.Mapping.AmountUnit == "" {
		state.Mapping.AmountUnit = AmountUnitYuan
	}
	if err := s.state.Save(ctx, accountID, bookPublicID, job.PublicID, state); err != nil {
		return nil, err
	}
	return s.Preview(ctx, accountID, bookPublicID, job.PublicID)
}

func (s *service) Confirm(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, request ConfirmRequest) (*ConfirmResponse, error) {
	if _, err := s.resolveWrite(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	s.confirmMu.Lock()
	defer s.confirmMu.Unlock()
	job, state, err := s.loadImportJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	if job.Status != types.FinanceIngestionJobStatusNeedsReview && job.Status != types.FinanceIngestionJobStatusCompleted {
		return nil, financeingestion.ErrInvalidState
	}
	if s.ledger == nil {
		return nil, errors.New("finance import ledger writer is not configured")
	}
	drafts, err := s.repository.ListDrafts(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, err
	}
	requested := make(map[string]struct{}, len(request.DraftIDs))
	for _, id := range request.DraftIDs {
		if id = strings.TrimSpace(id); id != "" {
			requested[id] = struct{}{}
		}
	}
	selected := 0
	for _, draft := range drafts {
		if draft.Selected && (len(requested) == 0 || hasID(requested, draft.PublicID)) {
			selected++
		}
	}
	if selected == 0 {
		return nil, ErrInvalidInput
	}
	response := &ConfirmResponse{}
	for _, draft := range drafts {
		if !draft.Selected || (len(requested) != 0 && !hasID(requested, draft.PublicID)) {
			response.Skipped++
			continue
		}
		metadata, ok := state.Drafts[draft.PublicID]
		if !ok {
			response.Failed++
			response.RowErrors = append(response.RowErrors, rowError(0, "draft", "draft_state_missing", "导入草稿状态缺失"))
			continue
		}
		if transactionID := state.ImportedDrafts[draft.PublicID]; transactionID != "" {
			response.Imported++
			response.TransactionIDs = append(response.TransactionIDs, transactionID)
			continue
		}
		if metadata.Kind != KindExpense && metadata.Kind != KindIncome {
			response.Failed++
			response.RowErrors = append(response.RowErrors, rowError(metadata.Row, "kind", "invalid_kind", "交易类型无效"))
			continue
		}
		if draft.AmountFen <= 0 || draft.OccurredAt == nil || strings.TrimSpace(draft.Merchant) == "" || strings.TrimSpace(draft.AccountPublicID) == "" {
			response.Failed++
			response.RowErrors = append(response.RowErrors, rowError(metadata.Row, "draft", "draft_incomplete", "草稿字段不完整"))
			continue
		}
		writeRequest := LedgerWriteRequest{
			BookID:         bookPublicID,
			IdempotencyKey: "finance-import:" + job.PublicID + ":" + draft.PublicID,
			Kind:           metadata.Kind,
			Merchant:       draft.Merchant,
			Note:           draft.Note,
			AmountFen:      draft.AmountFen,
			AccountID:      draft.AccountPublicID,
			CategoryID:     draft.CategoryPublicID,
			OccurredAt:     draft.OccurredAt.UTC(),
		}
		writeRequest.BodyHash = stableWriteHash(job.PublicID, draft.PublicID, writeRequest)
		result, writeErr := s.ledger.Write(ctx, accountID, writeRequest)
		if writeErr != nil {
			response.Failed++
			response.RowErrors = append(response.RowErrors, rowError(metadata.Row, "ledger", "ledger_write_failed", "入账失败"))
			continue
		}
		state.ImportedDrafts[draft.PublicID] = result.TransactionPublicID
		response.Imported++
		if result.TransactionPublicID != "" {
			response.TransactionIDs = append(response.TransactionIDs, result.TransactionPublicID)
		}
	}
	state.Stats = calculateStats(state, drafts)
	if err := s.state.Save(ctx, accountID, bookPublicID, job.PublicID, state); err != nil {
		return nil, err
	}
	if response.Failed == 0 && len(state.RowErrors) == 0 && job.Status == types.FinanceIngestionJobStatusNeedsReview {
		if err := s.repository.CompleteJob(ctx, accountID, bookPublicID, job.PublicID, "", s.clock()); err != nil {
			return nil, err
		}
	}
	completed, err := s.repository.GetJob(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, err
	}
	response.Job = *s.jobResponse(ctx, accountID, bookPublicID, completed, state)
	return response, nil
}

func (s *service) Cancel(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) error {
	book, err := s.resolveWrite(ctx, accountID, bookPublicID)
	if err != nil {
		return err
	}
	job, _, err := s.loadImportJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return err
	}
	state, err := s.state.Load(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return err
	}
	if err := s.repository.CancelJob(ctx, accountID, bookPublicID, job.PublicID, s.clock()); err != nil {
		return err
	}
	if state.ObjectPublicID != "" {
		if err := s.repository.DeleteObject(ctx, accountID, bookPublicID, state.ObjectPublicID); err != nil && !errors.Is(err, financeingestion.ErrNotFound) {
			return err
		}
	}
	if err := s.storage.Delete(ctx, accountID, book.InternalID, job.StorageKey); err != nil && !errors.Is(err, financestorage.ErrObjectNotFound) {
		return err
	}
	return s.state.Delete(ctx, accountID, bookPublicID, job.PublicID)
}

func (s *service) ProcessLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID string) error {
	if job.Kind != types.FinanceIngestionJobKindImport {
		return ErrUnsupportedJobKind
	}
	if job.AccountID == 0 || job.BookID == 0 || strings.TrimSpace(job.PublicID) == "" || strings.TrimSpace(workerID) == "" {
		return ErrInvalidInput
	}
	if s.state == nil {
		return ErrStateStoreNotConfigured
	}
	if s.duplicates == nil {
		return ErrDuplicateCheckerNotConfigured
	}
	state, err := s.state.Load(ctx, job.AccountID, book.PublicID, job.PublicID)
	if err != nil {
		return err
	}
	if state.Book.PublicID == "" {
		state.Book = book
	}
	object, err := s.storage.Open(ctx, job.AccountID, job.BookID, job.StorageKey)
	if err != nil {
		return s.failLeasedJob(ctx, job, book.PublicID, workerID, "source_unavailable", "导入文件暂时不可用", err)
	}
	data, readErr := io.ReadAll(io.LimitReader(object, s.limits.MaxBytes+1))
	closeErr := object.Close()
	if err := ctx.Err(); err != nil {
		return err
	}
	if readErr != nil || closeErr != nil || int64(len(data)) > s.limits.MaxBytes {
		return s.failLeasedJob(ctx, job, book.PublicID, workerID, "source_invalid", "导入文件无效", firstError(readErr, closeErr))
	}
	result, parseErr := s.parser.parse(ctx, data, state.MIMEType, state.Source, state.Mapping, book, s.recognitionEnabled, s.recognition)
	if parseErr != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
		code, message := parseFailure(parseErr)
		return s.failLeasedJob(ctx, job, book.PublicID, workerID, code, message, parseErr)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if state.Drafts == nil {
		state.Drafts = make(map[string]DraftMetadata)
	}
	if state.ImportedDrafts == nil {
		state.ImportedDrafts = make(map[string]string)
	}
	state.RowErrors = append([]RowError(nil), result.Errors...)
	state.Source = result.DetectedSource
	seenExternal, seenFingerprint := existingDuplicateKeys(state.Drafts)
	rows := append([]ParsedRow(nil), result.Rows...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].RowNumber < rows[j].RowNumber })
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		if existing, ok := metadataForRow(state.Drafts, row.RowNumber); ok {
			if existing.ExternalID != "" {
				seenExternal[duplicateKey(existing.Source, existing.ExternalID)] = existingID(state.Drafts, existing)
			}
			if existing.Fingerprint != "" {
				seenFingerprint[existing.Fingerprint] = existingID(state.Drafts, existing)
			}
			continue
		}
		if row.AccountPublicID == "" {
			row.AccountPublicID = state.DefaultAccountID
		}
		if row.CategoryPublicID == "" {
			row.CategoryPublicID = state.DefaultCategoryID
		}
		if row.AccountPublicID == "" {
			state.RowErrors = append(state.RowErrors, rowError(row.RowNumber, "account", "account_required", "缺少账户"))
			continue
		}
		fingerprint := BuildFingerprint(book.PublicID, row)
		duplicateOf := ""
		if row.ExternalID != "" {
			duplicateOf = seenExternal[duplicateKey(row.Source, row.ExternalID)]
		}
		if duplicateOf == "" {
			duplicateOf = seenFingerprint[fingerprint]
		}
		if duplicateOf == "" {
			duplicateOf, err = s.duplicates.Check(ctx, DuplicateRequest{
				AccountID:   job.AccountID,
				BookID:      book.PublicID,
				Source:      row.Source,
				ExternalID:  row.ExternalID,
				Fingerprint: fingerprint,
				AmountFen:   row.AmountFen,
				OccurredAt:  row.OccurredAt,
				Description: NormalizeDescription(row.Merchant + " " + row.Description),
			})
			if err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return ctxErr
				}
				return s.failLeasedJob(ctx, job, book.PublicID, workerID, "duplicate_check_failed", "重复检查暂时不可用", err)
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		var duplicatePtr *string
		if duplicateOf != "" {
			value := duplicateOf
			duplicatePtr = &value
		}
		draft, createErr := s.repository.CreateDraft(ctx, job.AccountID, book.PublicID, job.PublicID, workerID, financeingestion.DraftInput{
			Kind:             types.FinanceTransactionKind(row.Kind),
			Merchant:         row.Merchant,
			Note:             row.Description,
			AmountFen:        row.AmountFen,
			OccurredAt:       &row.OccurredAt,
			AccountPublicID:  row.AccountPublicID,
			CategoryPublicID: row.CategoryPublicID,
			DuplicateOf:      duplicatePtr,
			Selected:         duplicateOf == "",
		})
		if createErr != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			if errors.Is(createErr, financeingestion.ErrValidation) {
				state.RowErrors = append(state.RowErrors, rowError(row.RowNumber, "draft", "invalid_reference", "账户或分类无效"))
				continue
			}
			return s.failLeasedJob(ctx, job, book.PublicID, workerID, "draft_create_failed", "导入草稿暂时不可用", createErr)
		}
		metadata := DraftMetadata{Row: row.RowNumber, Source: row.Source, ExternalID: row.ExternalID, Fingerprint: fingerprint, Kind: row.Kind}
		state.Drafts[draft.PublicID] = metadata
		if row.ExternalID != "" {
			seenExternal[duplicateKey(row.Source, row.ExternalID)] = draft.PublicID
		}
		seenFingerprint[fingerprint] = draft.PublicID
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.state.Save(ctx, job.AccountID, book.PublicID, job.PublicID, state); err != nil {
			return err
		}
		progress := 0
		if result.TotalRows > 0 {
			progress = row.RowNumber * 100 / result.TotalRows
			if progress > 99 {
				progress = 99
			}
		}
		if err := s.repository.UpdateJobProgress(ctx, job.AccountID, book.PublicID, job.PublicID, workerID, progress, s.clock()); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	state.Stats = calculateStats(state, nil)
	if err := s.state.Save(ctx, job.AccountID, book.PublicID, job.PublicID, state); err != nil {
		return err
	}
	if len(state.RowErrors) > 0 {
		return s.repository.MarkJobNeedsReview(ctx, job.AccountID, book.PublicID, job.PublicID, workerID, s.clock())
	}
	return s.repository.CompleteJob(ctx, job.AccountID, book.PublicID, job.PublicID, workerID, s.clock())
}

func (s *service) FailLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID, errorCode, errorMessage string) error {
	if job.Kind != types.FinanceIngestionJobKindImport {
		return ErrUnsupportedJobKind
	}
	if strings.TrimSpace(book.PublicID) == "" || strings.TrimSpace(workerID) == "" || strings.TrimSpace(errorCode) == "" || strings.TrimSpace(errorMessage) == "" {
		return ErrInvalidInput
	}
	return s.repository.FailJob(ctx, job.AccountID, book.PublicID, job.PublicID, workerID, errorCode, errorMessage, s.clock())
}

func (s *service) resolveRead(ctx context.Context, accountID uint, bookPublicID string) (BookSettings, error) {
	if s.resolver == nil {
		return BookSettings{}, errors.New("finance import book resolver is not configured")
	}
	return s.resolver.Resolve(ctx, accountID, bookPublicID, false)
}

func (s *service) resolveWrite(ctx context.Context, accountID uint, bookPublicID string) (BookSettings, error) {
	if s.resolver == nil {
		return BookSettings{}, errors.New("finance import book resolver is not configured")
	}
	return s.resolver.Resolve(ctx, accountID, bookPublicID, true)
}

func (s *service) loadImportJob(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*types.FinanceIngestionJob, JobState, error) {
	if s.repository == nil {
		return nil, JobState{}, errors.New("finance import repository is not configured")
	}
	if s.state == nil {
		return nil, JobState{}, ErrStateStoreNotConfigured
	}
	job, err := s.repository.GetJob(ctx, accountID, bookPublicID, strings.TrimSpace(jobPublicID))
	if err != nil {
		return nil, JobState{}, err
	}
	if job.Kind != types.FinanceIngestionJobKindImport {
		return nil, JobState{}, financeingestion.ErrNotFound
	}
	state, err := s.state.Load(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, JobState{}, err
	}
	return job, state, nil
}

func (s *service) jobResponse(_ context.Context, _ uint, _ string, job *types.FinanceIngestionJob, state JobState) *JobResponse {
	return &JobResponse{
		ID:           job.PublicID,
		Kind:         job.Kind,
		Status:       job.Status,
		Progress:     job.Progress,
		Source:       state.Source,
		MIMEType:     state.MIMEType,
		SizeBytes:    state.SizeBytes,
		SHA256:       job.SHA256,
		ErrorCode:    job.ErrorCode,
		ErrorMessage: job.ErrorMessage,
		Stats:        state.Stats,
		CreatedAt:    job.CreatedAt,
		UpdatedAt:    job.UpdatedAt,
	}
}

func draftResponse(draft types.FinanceIngestionDraft, metadata DraftMetadata) DraftResponse {
	return DraftResponse{
		ID:               draft.PublicID,
		Row:              metadata.Row,
		Source:           metadata.Source,
		ExternalID:       metadata.ExternalID,
		Fingerprint:      metadata.Fingerprint,
		Kind:             metadata.Kind,
		Merchant:         draft.Merchant,
		Note:             draft.Note,
		AmountFen:        draft.AmountFen,
		OccurredAt:       draft.OccurredAt,
		AccountPublicID:  draft.AccountPublicID,
		CategoryPublicID: draft.CategoryPublicID,
		DuplicateOf:      draft.DuplicateOf,
		Selected:         draft.Selected,
		Version:          draft.Version,
	}
}

func calculateStats(state JobState, drafts []types.FinanceIngestionDraft) Stats {
	stats := state.Stats
	if stats.TotalRows == 0 {
		stats.TotalRows = len(state.RowErrors) + len(state.Drafts)
		if stats.TotalRows == 0 {
			stats.TotalRows = len(drafts)
		}
	}
	stats.Imported = len(state.ImportedDrafts)
	stats.Failed = len(state.RowErrors)
	stats.Skipped = 0
	if drafts != nil {
		for _, draft := range drafts {
			if !draft.Selected {
				stats.Skipped++
			}
		}
	}
	return stats
}

func stableWriteHash(jobID, draftID string, request LedgerWriteRequest) string {
	payload := struct {
		JobID, DraftID string
		Kind           string
		Merchant       string
		Note           string
		AmountFen      int64
		AccountID      string
		CategoryID     string
		OccurredAt     time.Time
	}{jobID, draftID, request.Kind, request.Merchant, request.Note, request.AmountFen, request.AccountID, request.CategoryID, request.OccurredAt.UTC()}
	data, _ := json.Marshal(payload)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (s *service) failLeasedJob(ctx context.Context, job types.FinanceIngestionJob, bookPublicID, workerID, code, message string, cause error) error {
	failErr := s.repository.FailJob(ctx, job.AccountID, bookPublicID, job.PublicID, workerID, code, message, s.clock())
	if failErr != nil {
		return fmt.Errorf("%w: mark failed: %v", causeOrDefault(cause), failErr)
	}
	return causeOrDefault(cause)
}

func causeOrDefault(err error) error {
	if err != nil {
		return err
	}
	return errors.New("finance import job failed")
}

func parseFailure(err error) (string, string) {
	switch {
	case errors.Is(err, ErrFeatureUnavailable):
		return "feature_unavailable", "该文件格式暂未开放"
	case errors.Is(err, ErrParseTimeout), errors.Is(err, context.DeadlineExceeded):
		return "parse_timeout", "文件解析超时"
	case errors.Is(err, ErrUnsupportedFormat):
		return "unsupported_format", "文件格式不支持"
	default:
		return "parse_failed", "文件解析失败"
	}
}

func normalizeMIME(value string) (string, error) {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(value))
	if err != nil {
		return "", err
	}
	return strings.ToLower(mediaType), nil
}

func firstError(first, second error) error {
	if first != nil {
		return first
	}
	return second
}

func duplicateKey(source Source, externalID string) string {
	return strings.ToLower(string(source)) + "\x00" + strings.TrimSpace(externalID)
}

func existingDuplicateKeys(drafts map[string]DraftMetadata) (map[string]string, map[string]string) {
	external := make(map[string]string)
	fingerprint := make(map[string]string)
	for id, metadata := range drafts {
		if metadata.ExternalID != "" {
			external[duplicateKey(metadata.Source, metadata.ExternalID)] = id
		}
		if metadata.Fingerprint != "" {
			fingerprint[metadata.Fingerprint] = id
		}
	}
	return external, fingerprint
}

func metadataForRow(drafts map[string]DraftMetadata, row int) (DraftMetadata, bool) {
	for _, metadata := range drafts {
		if metadata.Row == row {
			return metadata, true
		}
	}
	return DraftMetadata{}, false
}

func existingID(drafts map[string]DraftMetadata, metadata DraftMetadata) string {
	for id, value := range drafts {
		if value.Row == metadata.Row && value.Fingerprint == metadata.Fingerprint && value.ExternalID == metadata.ExternalID {
			return id
		}
	}
	return ""
}

func hasID(values map[string]struct{}, id string) bool {
	_, ok := values[id]
	return ok
}

// financeCoreBookResolver and financeCoreLedgerWriter are optional adapters
// for the existing financecore contracts. The application may use equivalent
// adapters when its composition root owns book lookup and transaction writes.
type financeCoreBookResolver struct{ repository financecore.Repository }

type BookResolverAdapter interface {
	BookResolver
	InternalBookResolver
}

func NewFinanceCoreBookResolver(repository financecore.Repository) BookResolverAdapter {
	if repository == nil {
		return nil
	}
	return financeCoreBookResolver{repository: repository}
}

func (r financeCoreBookResolver) Resolve(ctx context.Context, accountID uint, bookPublicID string, write bool) (BookSettings, error) {
	var row *financeBookView
	if write {
		value, resolveErr := r.repository.GetWritableBook(ctx, accountID, bookPublicID)
		if resolveErr != nil {
			return BookSettings{}, resolveErr
		}
		row = &financeBookView{ID: value.ID, PublicID: value.PublicID, Timezone: value.Timezone, Currency: value.Currency}
	} else {
		value, resolveErr := r.repository.GetAuthorizedBook(ctx, accountID, bookPublicID)
		if resolveErr != nil {
			return BookSettings{}, resolveErr
		}
		row = &financeBookView{ID: value.ID, PublicID: value.PublicID, Timezone: value.Timezone, Currency: value.Currency}
	}
	return row.settings(), nil
}

func (r financeCoreBookResolver) ResolveInternal(ctx context.Context, accountID, bookID uint) (BookSettings, error) {
	books, err := r.repository.ListBooks(ctx, accountID)
	if err != nil {
		return BookSettings{}, err
	}
	for _, book := range books {
		if book.ID == bookID {
			return financeBookView{ID: book.ID, PublicID: book.PublicID, Timezone: book.Timezone, Currency: book.Currency}.settings(), nil
		}
	}
	return BookSettings{}, financeingestion.ErrForbidden
}

func (r financeCoreBookResolver) ResolvePublicID(ctx context.Context, accountID, bookID uint) (string, error) {
	book, err := r.ResolveInternal(ctx, accountID, bookID)
	if err != nil {
		return "", err
	}
	return book.PublicID, nil
}

type financeBookView struct {
	ID       uint
	PublicID string
	Timezone string
	Currency string
}

func (v financeBookView) settings() BookSettings {
	return BookSettings{InternalID: v.ID, PublicID: v.PublicID, Timezone: v.Timezone, Currency: v.Currency}
}

type financeCoreLedgerWriter struct{ repository financecore.Repository }

func NewFinanceCoreLedgerWriter(repository financecore.Repository) LedgerWriter {
	if repository == nil {
		return nil
	}
	return financeCoreLedgerWriter{repository: repository}
}

func (w financeCoreLedgerWriter) Write(ctx context.Context, accountID uint, request LedgerWriteRequest) (LedgerWriteResult, error) {
	transaction, err := w.repository.CreateTransaction(ctx, accountID, request.BookID, request.IdempotencyKey, request.BodyHash, financecore.TransactionInput{
		Merchant:        request.Merchant,
		Note:            request.Note,
		Kind:            request.Kind,
		SourceAccountID: request.AccountID,
		CategoryID:      request.CategoryID,
		AmountFen:       request.AmountFen,
		OccurredAt:      request.OccurredAt.UTC(),
	})
	if err != nil {
		return LedgerWriteResult{}, err
	}
	if transaction == nil {
		return LedgerWriteResult{}, nil
	}
	return LedgerWriteResult{TransactionPublicID: transaction.ID}, nil
}

// NewFinanceLedgerWriter adapts the application ledger service. An empty
// category is passed through so financeledger can apply its merchant rule;
// an explicit draft category is never replaced here.
func NewFinanceLedgerWriter(ledger financeledger.Service) LedgerWriter {
	if ledger == nil {
		return nil
	}
	return financeLedgerWriter{ledger: ledger}
}

type financeLedgerWriter struct{ ledger financeledger.Service }

func (w financeLedgerWriter) Write(ctx context.Context, accountID uint, request LedgerWriteRequest) (LedgerWriteResult, error) {
	transaction, err := w.ledger.CreateTransaction(ctx, accountID, request.BookID, request.IdempotencyKey, request.BodyHash, financeledger.TransactionRequest{
		Merchant:        request.Merchant,
		Note:            request.Note,
		Kind:            request.Kind,
		AmountFen:       request.AmountFen,
		SourceAccountID: request.AccountID,
		CategoryID:      request.CategoryID,
		OccurredAt:      request.OccurredAt.UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return LedgerWriteResult{}, err
	}
	if transaction == nil {
		return LedgerWriteResult{}, nil
	}
	return LedgerWriteResult{TransactionPublicID: transaction.ID}, nil
}
