package financerecognition

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"mime"
	"strings"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	recognitionservice "github.com/icowan/cardbill/internal/services/financerecognition"
	"github.com/icowan/cardbill/internal/services/financestorage"
)

type Service interface {
	CreateJob(context.Context, uint, string, CreateInput) (*JobResponse, error)
	ListJobs(context.Context, uint, string, ListJobsRequest) ([]JobSummaryResponse, error)
	GetJob(context.Context, uint, string, string) (*JobResponse, error)
	CancelJob(context.Context, uint, string, string) (*JobResponse, error)
	UpdateDraft(context.Context, uint, string, string, string, DraftPatchRequest) (*DraftResponse, error)
	Confirm(context.Context, uint, string, string, ConfirmRequest) (*ConfirmResponse, error)
}

type ServiceOption func(*service)

func WithEnabled(enabled bool) ServiceOption {
	return func(s *service) { s.enabled = enabled }
}

func WithRetentionResolver(resolver recognitionservice.RetentionResolver) ServiceOption {
	return func(s *service) { s.retentionResolver = resolver }
}

type service struct {
	repository        financeingestion.Repository
	storage           financestorage.Service
	resolver          BookResolver
	provider          recognitionservice.Provider
	ledger            LedgerWriter
	retentionResolver recognitionservice.RetentionResolver
	enabled           bool
}

func NewService(
	repository financeingestion.Repository,
	storage financestorage.Service,
	resolver BookResolver,
	provider recognitionservice.Provider,
	ledger LedgerWriter,
	options ...ServiceOption,
) Service {
	svc := &service{
		repository: repository,
		storage:    storage,
		resolver:   resolver,
		provider:   provider,
		ledger:     ledger,
		enabled:    provider != nil,
	}
	for _, option := range options {
		option(svc)
	}
	return svc
}

func (s *service) CreateJob(ctx context.Context, accountID uint, bookPublicID string, input CreateInput) (*JobResponse, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	if s.repository == nil || s.storage == nil || s.resolver == nil {
		return nil, encode.NewFinanceError(encode.FinanceInternal, "识别存储未配置")
	}
	if accountID == 0 || strings.TrimSpace(bookPublicID) == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "账本参数无效")
	}
	if strings.TrimSpace(input.Text) != "" && len(input.Data) != 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "识别来源无效")
	}
	if strings.TrimSpace(input.Text) == "" && len(input.Data) == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请提供凭证文件或剪贴板文本")
	}
	source, err := normalizeRecognitionSource(input)
	if err != nil {
		return nil, err
	}
	bookID, err := s.resolver.ResolveBookID(ctx, accountID, bookPublicID, true)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if s.retentionResolver == nil {
		return nil, encode.NewFinanceError(encode.FinanceInternal, "隐私偏好未配置")
	}
	retention, err := s.retentionResolver.ResolveOriginalImageRetention(ctx, accountID)
	if err != nil || !retention.Valid() {
		return nil, encode.NewFinanceError(encode.FinanceInternal, "隐私偏好暂时不可用")
	}
	declaredMIME := strings.TrimSpace(input.MIMEType)
	data := input.Data
	if strings.TrimSpace(input.Text) != "" {
		declaredMIME = "text/plain"
		data = []byte(input.Text)
	}
	if len(data) > int(financestorage.MaxObjectSize) {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "文件不能超过 10 MiB")
	}
	now := time.Now().UTC()
	expiresAt := now.Add(recognitionservice.RetentionFailureDuration)
	if retention == recognitionservice.RetentionKeep30Days {
		expiresAt = now.Add(recognitionservice.RetentionKeepDuration)
	}
	object, err := s.storage.Write(ctx, accountID, bookID, declaredMIME, bytes.NewReader(data))
	if err != nil {
		return nil, mapStorageError(err)
	}
	metadata, err := s.repository.CreateObject(ctx, accountID, bookPublicID, financeingestion.ObjectInput{
		StorageKey: object.Key,
		MIMEType:   object.MIMEType,
		SizeBytes:  object.Size,
		SHA256:     object.SHA256,
		ExpiresAt:  &expiresAt,
	})
	if err != nil {
		_ = s.storage.Delete(ctx, accountID, bookID, object.Key)
		return nil, mapRepositoryError(err)
	}
	job, err := s.repository.CreateJob(ctx, accountID, bookPublicID, financeingestion.CreateJobInput{
		Kind:       types.FinanceIngestionJobKindRecognition,
		Source:     source,
		StorageKey: object.Key,
		SHA256:     object.SHA256,
	})
	if err != nil {
		_ = s.repository.DeleteObject(ctx, accountID, bookPublicID, metadata.PublicID)
		_ = s.storage.Delete(ctx, accountID, bookID, object.Key)
		return nil, mapRepositoryError(err)
	}
	return s.jobResponse(ctx, accountID, bookPublicID, job)
}

func (s *service) ListJobs(ctx context.Context, accountID uint, bookPublicID string, request ListJobsRequest) ([]JobSummaryResponse, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	if s.repository == nil {
		return nil, encode.NewFinanceError(encode.FinanceInternal, "识别任务存储未配置")
	}
	if err := s.requireReadAccess(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	limit := request.Limit
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 50 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "limit 必须在 1 到 50 之间")
	}
	statuses := make([]types.FinanceIngestionJobStatus, 0, len(request.Statuses))
	for _, value := range request.Statuses {
		status := types.FinanceIngestionJobStatus(strings.TrimSpace(value))
		if !validListStatus(status) {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "statuses 包含无效任务状态")
		}
		statuses = append(statuses, status)
	}
	jobs, err := s.repository.ListJobsByKind(ctx, accountID, bookPublicID, financeingestion.JobListFilter{
		Kind:     types.FinanceIngestionJobKindRecognition,
		Statuses: statuses,
		Limit:    limit,
	})
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	response := make([]JobSummaryResponse, len(jobs))
	for i := range jobs {
		response[i] = jobSummaryResponse(&jobs[i])
	}
	return response, nil
}

func (s *service) GetJob(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*JobResponse, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	if err := s.requireReadAccess(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	job, err := s.loadRecognitionJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	return s.jobResponse(ctx, accountID, bookPublicID, job)
}

func (s *service) CancelJob(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*JobResponse, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	if err := s.requireWriteAccess(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	job, err := s.loadRecognitionJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	if err := s.repository.CancelJob(ctx, accountID, bookPublicID, job.PublicID, time.Now().UTC()); err != nil {
		return nil, mapRepositoryError(err)
	}
	job, err = s.repository.GetJob(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.jobResponse(ctx, accountID, bookPublicID, job)
}

func (s *service) UpdateDraft(ctx context.Context, accountID uint, bookPublicID, jobPublicID, draftPublicID string, patch DraftPatchRequest) (*DraftResponse, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	if err := s.requireWriteAccess(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	job, err := s.loadRecognitionJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	if job.Status != types.FinanceIngestionJobStatusNeedsReview {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "任务尚未进入复核状态")
	}
	drafts, err := s.repository.ListDrafts(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	var current *types.FinanceIngestionDraft
	for i := range drafts {
		if drafts[i].PublicID == draftPublicID {
			current = &drafts[i]
			break
		}
	}
	if current == nil {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "交易草稿不存在")
	}
	input, err := mergeDraft(*current, patch)
	if err != nil {
		return nil, err
	}
	expectedVersion := patch.Version
	if expectedVersion == 0 {
		expectedVersion = current.Version
	}
	updated, err := s.repository.UpdateDraft(ctx, accountID, bookPublicID, current.PublicID, expectedVersion, input)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return draftResponse(updated), nil
}

func (s *service) Confirm(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, request ConfirmRequest) (*ConfirmResponse, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	if s.repository == nil || s.ledger == nil {
		return nil, encode.NewFinanceError(encode.FinanceInternal, "识别确认未配置")
	}
	if err := s.requireWriteAccess(ctx, accountID, bookPublicID); err != nil {
		return nil, err
	}
	job, err := s.loadRecognitionJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, err
	}
	if job.Status != types.FinanceIngestionJobStatusNeedsReview && job.Status != types.FinanceIngestionJobStatusCompleted {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "任务当前不能确认")
	}
	drafts, err := s.repository.ListDrafts(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	requested := make(map[string]bool, len(request.DraftIDs))
	for _, id := range request.DraftIDs {
		if strings.TrimSpace(id) != "" {
			requested[id] = true
		}
	}
	selected := make([]types.FinanceIngestionDraft, 0, len(drafts))
	for _, draft := range drafts {
		if !draft.Selected || (len(requested) != 0 && !requested[draft.PublicID]) {
			continue
		}
		selected = append(selected, draft)
	}
	if len(selected) == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请至少选择一笔交易草稿")
	}
	type preparedTransaction struct {
		draft          types.FinanceIngestionDraft
		input          LedgerTransaction
		idempotencyKey string
		bodyHash       string
	}
	prepared := make([]preparedTransaction, 0, len(selected))
	for _, draft := range selected {
		input, err := ledgerInput(draft)
		if err != nil {
			return nil, err
		}
		body, _ := json.Marshal(struct {
			JobID   string            `json:"jobId"`
			DraftID string            `json:"draftId"`
			Input   LedgerTransaction `json:"input"`
		}{JobID: job.PublicID, DraftID: draft.PublicID, Input: input})
		hash := sha256.Sum256(body)
		prepared = append(prepared, preparedTransaction{draft: draft, input: input, idempotencyKey: job.PublicID + ":" + draft.PublicID, bodyHash: hex.EncodeToString(hash[:])})
	}
	inputs := make([]LedgerTransactionValidation, len(prepared))
	for i := range prepared {
		inputs[i] = LedgerTransactionValidation{Transaction: prepared[i].input, IdempotencyKey: prepared[i].idempotencyKey, BodyHash: prepared[i].bodyHash}
	}
	if err := s.ledger.ValidateTransactions(ctx, accountID, bookPublicID, inputs, job.Status == types.FinanceIngestionJobStatusCompleted); err != nil {
		return nil, mapLedgerError(err)
	}
	transactions := make([]LedgerTransactionResult, 0, len(prepared))
	for _, item := range prepared {
		var transaction *LedgerTransactionResult
		if item.input.Kind == string(types.FinanceTransactionKindRepayment) && item.input.StatementID != "" {
			transaction, err = s.ledger.RecordStatementRepayment(ctx, accountID, bookPublicID, item.idempotencyKey, item.bodyHash, item.input)
		} else {
			transaction, err = s.ledger.CreateTransaction(ctx, accountID, bookPublicID, item.idempotencyKey, item.bodyHash, item.input)
		}
		if err != nil {
			return nil, mapLedgerError(err)
		}
		if transaction != nil {
			transactions = append(transactions, *transaction)
		}
	}
	if job.Status == types.FinanceIngestionJobStatusNeedsReview {
		if err := s.repository.CompleteJob(ctx, accountID, bookPublicID, job.PublicID, "", time.Now().UTC()); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	completed, err := s.repository.GetJob(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	response, err := s.jobResponse(ctx, accountID, bookPublicID, completed)
	if err != nil {
		return nil, err
	}
	return &ConfirmResponse{Job: response, Transactions: transactions}, nil
}

func (s *service) requireEnabled() error {
	if !s.enabled {
		return encode.NewFinanceError(encode.FinanceFeatureUnavailable, "凭证识别暂未开放")
	}
	if s.provider == nil {
		return encode.NewFinanceError(encode.FinanceInternal, "识别服务未配置")
	}
	return nil
}

func (s *service) requireWriteAccess(ctx context.Context, accountID uint, bookPublicID string) error {
	if s.resolver == nil {
		return encode.NewFinanceError(encode.FinanceInternal, "账本权限未配置")
	}
	if _, err := s.resolver.ResolveBookID(ctx, accountID, bookPublicID, true); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

func (s *service) requireReadAccess(ctx context.Context, accountID uint, bookPublicID string) error {
	if s.resolver == nil {
		return encode.NewFinanceError(encode.FinanceInternal, "账本权限未配置")
	}
	if _, err := s.resolver.ResolveBookID(ctx, accountID, bookPublicID, false); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

func (s *service) loadRecognitionJob(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*types.FinanceIngestionJob, error) {
	if s.repository == nil {
		return nil, encode.NewFinanceError(encode.FinanceInternal, "识别任务存储未配置")
	}
	job, err := s.repository.GetJob(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if job.Kind != types.FinanceIngestionJobKindRecognition {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "识别任务不存在")
	}
	return job, nil
}

func (s *service) jobResponse(ctx context.Context, accountID uint, bookPublicID string, job *types.FinanceIngestionJob) (*JobResponse, error) {
	drafts, err := s.repository.ListDrafts(ctx, accountID, bookPublicID, job.PublicID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	response := &JobResponse{
		ID:           job.PublicID,
		Kind:         string(job.Kind),
		Source:       string(job.Source),
		Status:       string(job.Status),
		Progress:     job.Progress,
		Attempt:      job.Attempt,
		CreatedAt:    job.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:    job.UpdatedAt.UTC().Format(time.RFC3339Nano),
		ErrorCode:    job.ErrorCode,
		ErrorMessage: job.ErrorMessage,
		Drafts:       make([]DraftResponse, len(drafts)),
	}
	if job.NextAttemptAt != nil {
		response.NextAttemptAt = job.NextAttemptAt.UTC().Format(time.RFC3339Nano)
	}
	if job.ErrorCode != "" || job.ErrorMessage != "" {
		response.Error = &JobErrorResponse{Code: job.ErrorCode, Message: job.ErrorMessage}
	}
	for i := range drafts {
		response.Drafts[i] = *draftResponse(&drafts[i])
	}
	return response, nil
}

func mergeDraft(current types.FinanceIngestionDraft, patch DraftPatchRequest) (financeingestion.DraftInput, error) {
	input := financeingestion.DraftInput{
		Kind:                       current.Kind,
		Merchant:                   current.Merchant,
		Note:                       current.Note,
		AmountFen:                  current.AmountFen,
		OccurredAt:                 current.OccurredAt,
		AccountPublicID:            current.AccountPublicID,
		DestinationAccountPublicID: current.DestinationAccountPublicID,
		CategoryPublicID:           current.CategoryPublicID,
		SuggestedCategoryName:      current.SuggestedCategoryName,
		StatementPublicID:          current.StatementPublicID,
		ConfidenceBPS:              current.ConfidenceBPS,
		DuplicateOf:                current.DuplicateOf,
		Selected:                   current.Selected,
	}
	if patch.Kind != nil {
		input.Kind = types.FinanceTransactionKind(strings.TrimSpace(*patch.Kind))
	}
	if patch.Merchant != nil {
		input.Merchant = strings.TrimSpace(*patch.Merchant)
	}
	if patch.Note != nil {
		input.Note = strings.TrimSpace(*patch.Note)
	}
	if patch.AmountFen != nil {
		input.AmountFen = *patch.AmountFen
	}
	if patch.OccurredAt != nil {
		parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(*patch.OccurredAt))
		if err != nil {
			return financeingestion.DraftInput{}, encode.NewFinanceError(encode.FinanceValidation, "occurredAt 必须是 ISO 8601")
		}
		parsed = parsed.UTC()
		input.OccurredAt = &parsed
	}
	if patch.AccountPublicID != nil {
		input.AccountPublicID = strings.TrimSpace(*patch.AccountPublicID)
	}
	if patch.DestinationAccountPublicID != nil {
		input.DestinationAccountPublicID = strings.TrimSpace(*patch.DestinationAccountPublicID)
	}
	if patch.CategoryPublicID != nil {
		input.CategoryPublicID = strings.TrimSpace(*patch.CategoryPublicID)
		if input.CategoryPublicID != "" {
			input.SuggestedCategoryName = ""
		}
	}
	if patch.StatementPublicID != nil {
		input.StatementPublicID = strings.TrimSpace(*patch.StatementPublicID)
	}
	if patch.ConfidenceBPS != nil {
		input.ConfidenceBPS = *patch.ConfidenceBPS
	}
	if patch.DuplicateOf != nil {
		value := strings.TrimSpace(*patch.DuplicateOf)
		input.DuplicateOf = &value
	}
	if patch.Selected != nil {
		input.Selected = *patch.Selected
	}
	return input, nil
}

func ledgerInput(draft types.FinanceIngestionDraft) (LedgerTransaction, error) {
	if strings.TrimSpace(draft.Merchant) == "" || draft.AmountFen <= 0 || draft.OccurredAt == nil {
		return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "请补全摘要、金额和时间后再确认")
	}
	input := LedgerTransaction{
		Merchant:             draft.Merchant,
		Note:                 draft.Note,
		Kind:                 string(draft.Kind),
		AmountFen:            draft.AmountFen,
		SourceAccountID:      draft.AccountPublicID,
		DestinationAccountID: draft.DestinationAccountPublicID,
		CategoryID:           draft.CategoryPublicID,
		StatementID:          draft.StatementPublicID,
		OccurredAt:           draft.OccurredAt.UTC(),
	}
	switch draft.Kind {
	case types.FinanceTransactionKindExpense:
		if input.SourceAccountID == "" || input.CategoryID == "" {
			return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "支出需要选择付款账户和支出分类")
		}
	case types.FinanceTransactionKindIncome:
		if input.SourceAccountID == "" || input.CategoryID == "" {
			return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "收入需要选择入账账户和收入分类")
		}
	case types.FinanceTransactionKindRefund:
		if input.SourceAccountID == "" || input.CategoryID == "" {
			return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "退款需要选择入账账户和原支出分类")
		}
	case types.FinanceTransactionKindTransfer:
		if input.SourceAccountID == "" || input.DestinationAccountID == "" || input.SourceAccountID == input.DestinationAccountID {
			return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "转账需要选择不同的来源账户和目标账户")
		}
	case types.FinanceTransactionKindRepayment:
		if input.SourceAccountID == "" || input.DestinationAccountID == "" || input.SourceAccountID == input.DestinationAccountID {
			return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "还款需要选择不同的还款账户和信用卡或贷款账户")
		}
	default:
		return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "交易类型无效")
	}
	if input.StatementID != "" && draft.Kind != types.FinanceTransactionKindRepayment {
		return LedgerTransaction{}, encode.NewFinanceError(encode.FinanceValidation, "只有还款可以关联账单")
	}
	return input, nil
}

func draftResponse(draft *types.FinanceIngestionDraft) *DraftResponse {
	response := &DraftResponse{
		ID:                         draft.PublicID,
		Kind:                       string(draft.Kind),
		Merchant:                   draft.Merchant,
		Note:                       draft.Note,
		AmountFen:                  draft.AmountFen,
		AccountPublicID:            draft.AccountPublicID,
		DestinationAccountPublicID: draft.DestinationAccountPublicID,
		CategoryPublicID:           draft.CategoryPublicID,
		SuggestedCategoryName:      draft.SuggestedCategoryName,
		StatementPublicID:          draft.StatementPublicID,
		ConfidenceBPS:              draft.ConfidenceBPS,
		Confidence:                 float64(draft.ConfidenceBPS) / 10000,
		DuplicateOf:                draft.DuplicateOf,
		Selected:                   draft.Selected,
		Version:                    draft.Version,
	}
	if draft.OccurredAt != nil {
		response.OccurredAt = draft.OccurredAt.UTC().Format(time.RFC3339Nano)
	}
	return response
}

func jobSummaryResponse(job *types.FinanceIngestionJob) JobSummaryResponse {
	response := JobSummaryResponse{
		ID:           job.PublicID,
		Kind:         string(job.Kind),
		Source:       string(job.Source),
		Status:       string(job.Status),
		Progress:     job.Progress,
		Attempt:      job.Attempt,
		CreatedAt:    job.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:    job.UpdatedAt.UTC().Format(time.RFC3339Nano),
		ErrorCode:    job.ErrorCode,
		ErrorMessage: job.ErrorMessage,
	}
	if job.NextAttemptAt != nil {
		response.NextAttemptAt = job.NextAttemptAt.UTC().Format(time.RFC3339Nano)
	}
	if job.ErrorCode != "" || job.ErrorMessage != "" {
		response.Error = &JobErrorResponse{Code: job.ErrorCode, Message: job.ErrorMessage}
	}
	return response
}

func normalizeRecognitionSource(input CreateInput) (types.FinanceIngestionJobSource, error) {
	source := types.FinanceIngestionJobSource(strings.TrimSpace(input.Source))
	if source == "" {
		if strings.TrimSpace(input.Text) != "" {
			source = types.FinanceIngestionJobSourceClipboard
		} else {
			source = types.FinanceIngestionJobSourceScreenshot
		}
	}
	switch source {
	case types.FinanceIngestionJobSourceClipboard:
		if strings.TrimSpace(input.Text) == "" || len(input.Data) != 0 {
			return "", encode.NewFinanceError(encode.FinanceValidation, "剪贴板来源必须提供文本")
		}
	case types.FinanceIngestionJobSourceScreenshot:
		if len(input.Data) == 0 || strings.TrimSpace(input.Text) != "" {
			return "", encode.NewFinanceError(encode.FinanceValidation, "截图来源必须提供文件")
		}
	case types.FinanceIngestionJobSourceCamera:
		mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(input.MIMEType))
		mediaType = strings.ToLower(mediaType)
		if err != nil || (mediaType != "image/png" && mediaType != "image/jpeg") || len(input.Data) == 0 || strings.TrimSpace(input.Text) != "" {
			return "", encode.NewFinanceError(encode.FinanceValidation, "相机来源必须提供图片")
		}
	default:
		return "", encode.NewFinanceError(encode.FinanceValidation, "source 必须是 screenshot、camera 或 clipboard")
	}
	return source, nil
}

func validListStatus(status types.FinanceIngestionJobStatus) bool {
	switch status {
	case types.FinanceIngestionJobStatusQueued, types.FinanceIngestionJobStatusProcessing, types.FinanceIngestionJobStatusNeedsReview, types.FinanceIngestionJobStatusCompleted, types.FinanceIngestionJobStatusFailed, types.FinanceIngestionJobStatusCancelled:
		return true
	default:
		return false
	}
}

func mapRepositoryError(err error) error {
	if err == nil {
		return nil
	}
	var financeErr *encode.FinanceError
	if errors.As(err, &financeErr) {
		return financeErr
	}
	switch {
	case errors.Is(err, financeingestion.ErrForbidden):
		return encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
	case errors.Is(err, financeingestion.ErrNotFound):
		return encode.NewFinanceError(encode.FinanceNotFound, "识别任务不存在")
	case errors.Is(err, financeingestion.ErrValidation):
		return encode.NewFinanceError(encode.FinanceValidation, "识别参数无效")
	case errors.Is(err, financeingestion.ErrConflict), errors.Is(err, financeingestion.ErrInvalidState), errors.Is(err, financeingestion.ErrLeaseLost):
		return encode.NewFinanceError(encode.FinanceConflict, "识别任务状态已变化")
	default:
		return encode.NewFinanceError(encode.FinanceInternal, "识别任务暂时不可用")
	}
}

func mapStorageError(err error) error {
	switch {
	case errors.Is(err, financestorage.ErrObjectTooLarge):
		return encode.NewFinanceError(encode.FinanceValidation, "文件不能超过 10 MiB")
	case errors.Is(err, financestorage.ErrUnsupportedMIME), errors.Is(err, financestorage.ErrContentTypeMismatch), errors.Is(err, financestorage.ErrInvalidContent), errors.Is(err, financestorage.ErrInvalidNamespace):
		return encode.NewFinanceError(encode.FinanceValidation, "文件格式或内容无效")
	default:
		return encode.NewFinanceError(encode.FinanceInternal, "文件存储暂时不可用")
	}
}

func mapLedgerError(err error) error {
	var financeErr *encode.FinanceError
	if errors.As(err, &financeErr) {
		return financeErr
	}
	return encode.NewFinanceError(encode.FinanceInternal, "交易入账暂时不可用")
}
