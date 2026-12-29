package financeingestion

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxIngestionSizeBytes int64 = 10 * 1024 * 1024

var (
	ErrNotFound     = errors.New("finance ingestion record not found")
	ErrForbidden    = errors.New("finance ingestion access forbidden")
	ErrValidation   = errors.New("finance ingestion validation failed")
	ErrConflict     = errors.New("finance ingestion version or state conflict")
	ErrLeaseLost    = errors.New("finance ingestion lease lost")
	ErrInvalidState = errors.New("finance ingestion state is invalid")
)

type ObjectInput struct {
	StorageKey string
	MIMEType   string
	SizeBytes  int64
	SHA256     string
	ExpiresAt  *time.Time
}

type CreateJobInput struct {
	Kind       types.FinanceIngestionJobKind
	Source     types.FinanceIngestionJobSource
	StorageKey string
	SHA256     string
}

type JobListFilter struct {
	Kind     types.FinanceIngestionJobKind
	Statuses []types.FinanceIngestionJobStatus
	Limit    int
}

type DraftInput struct {
	Kind                       types.FinanceTransactionKind
	Merchant                   string
	Note                       string
	AmountFen                  int64
	OccurredAt                 *time.Time
	AccountPublicID            string
	DestinationAccountPublicID string
	CategoryPublicID           string
	SuggestedCategoryName      string
	StatementPublicID          string
	ConfidenceBPS              int
	DuplicateOf                *string
	Selected                   bool
}

// Repository is the persistence boundary for upload objects, ingestion jobs, and drafts.
type Repository interface {
	CreateObject(ctx context.Context, accountID uint, bookPublicID string, input ObjectInput) (*types.FinanceIngestionObject, error)
	GetObject(ctx context.Context, accountID uint, bookPublicID, publicID string) (*types.FinanceIngestionObject, error)
	DeleteObject(ctx context.Context, accountID uint, bookPublicID, publicID string) error
	ListExpiredObjects(ctx context.Context, now time.Time, limit int) ([]types.FinanceIngestionObject, error)
	DeleteObjectMetadata(ctx context.Context, accountID, bookID uint, publicID string) error

	CreateJob(ctx context.Context, accountID uint, bookPublicID string, input CreateJobInput) (*types.FinanceIngestionJob, error)
	GetJob(ctx context.Context, accountID uint, bookPublicID, publicID string) (*types.FinanceIngestionJob, error)
	ListJobs(ctx context.Context, accountID uint, bookPublicID string, status *types.FinanceIngestionJobStatus) ([]types.FinanceIngestionJob, error)
	ListJobsByKind(ctx context.Context, accountID uint, bookPublicID string, filter JobListFilter) ([]types.FinanceIngestionJob, error)
	LeaseJobs(ctx context.Context, workerID string, now, leaseUntil time.Time, limit int) ([]types.FinanceIngestionJob, error)
	LeaseJobsByKind(ctx context.Context, kind types.FinanceIngestionJobKind, workerID string, now, leaseUntil time.Time, limit int) ([]types.FinanceIngestionJob, error)
	RenewJobLease(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, leaseUntil time.Time) error
	ScheduleJobRetry(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, nextAttemptAt time.Time) error
	UpdateJobProgress(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, progress int, now time.Time) error
	MarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) error
	CompleteJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) error
	FailJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID, errorCode, errorMessage string, now time.Time) error
	FailLeasedJob(ctx context.Context, accountID uint, publicID, workerID, errorCode, errorMessage string, now time.Time) error
	CancelJob(ctx context.Context, accountID uint, bookPublicID, publicID string, now time.Time) error

	CreateDraft(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, input DraftInput) (*types.FinanceIngestionDraft, error)
	ReplaceDraftsAndMarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, inputs []DraftInput, now time.Time) ([]types.FinanceIngestionDraft, error)
	GetDraft(ctx context.Context, accountID uint, bookPublicID, publicID string) (*types.FinanceIngestionDraft, error)
	ListDrafts(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) ([]types.FinanceIngestionDraft, error)
	UpdateDraft(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64, input DraftInput) (*types.FinanceIngestionDraft, error)
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateObject(ctx context.Context, accountID uint, bookPublicID string, input ObjectInput) (*types.FinanceIngestionObject, error) {
	if err := validateObjectInput(input); err != nil {
		return nil, err
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	object := &types.FinanceIngestionObject{
		PublicID:   newPublicID(),
		AccountID:  accountID,
		BookID:     bookID,
		StorageKey: input.StorageKey,
		MIMEType:   input.MIMEType,
		SizeBytes:  input.SizeBytes,
		SHA256:     input.SHA256,
		ExpiresAt:  utcTimePtr(input.ExpiresAt),
		CreatedAt:  now,
	}
	if err := r.db.WithContext(ctx).Create(object).Error; err != nil {
		return nil, err
	}
	return object, nil
}

func (r *repository) GetObject(ctx context.Context, accountID uint, bookPublicID, publicID string) (*types.FinanceIngestionObject, error) {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	var object types.FinanceIngestionObject
	err = r.db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND public_id = ?", accountID, bookID, publicID).First(&object).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &object, nil
}

func (r *repository) DeleteObject(ctx context.Context, accountID uint, bookPublicID, publicID string) error {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	result := r.db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND public_id = ?", accountID, bookID, publicID).Delete(&types.FinanceIngestionObject{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) ListExpiredObjects(ctx context.Context, now time.Time, limit int) ([]types.FinanceIngestionObject, error) {
	if limit < 1 || limit > 1000 {
		return nil, fmt.Errorf("%w: invalid expired object limit", ErrValidation)
	}
	var objects []types.FinanceIngestionObject
	err := r.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at <= ?", now.UTC()).
		Order("expires_at, id").
		Limit(limit).
		Find(&objects).Error
	return objects, err
}

func (r *repository) DeleteObjectMetadata(ctx context.Context, accountID, bookID uint, publicID string) error {
	if accountID == 0 || bookID == 0 || strings.TrimSpace(publicID) == "" {
		return fmt.Errorf("%w: invalid object metadata identity", ErrValidation)
	}
	result := r.db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND public_id = ?", accountID, bookID, publicID).Delete(&types.FinanceIngestionObject{})
	return result.Error
}

func (r *repository) CreateJob(ctx context.Context, accountID uint, bookPublicID string, input CreateJobInput) (*types.FinanceIngestionJob, error) {
	if err := validateJobInput(input); err != nil {
		return nil, err
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	job := &types.FinanceIngestionJob{
		PublicID:   newPublicID(),
		AccountID:  accountID,
		BookID:     bookID,
		Kind:       input.Kind,
		Status:     types.FinanceIngestionJobStatusQueued,
		Source:     input.Source,
		Progress:   0,
		StorageKey: input.StorageKey,
		SHA256:     input.SHA256,
		Attempt:    0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := r.db.WithContext(ctx).Create(job).Error; err != nil {
		return nil, err
	}
	return job, nil
}

func (r *repository) GetJob(ctx context.Context, accountID uint, bookPublicID, publicID string) (*types.FinanceIngestionJob, error) {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	return r.getJob(ctx, r.db, accountID, bookID, publicID)
}

func (r *repository) ListJobs(ctx context.Context, accountID uint, bookPublicID string, status *types.FinanceIngestionJobStatus) ([]types.FinanceIngestionJob, error) {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	query := r.db.WithContext(ctx).Where("account_id = ? AND book_id = ?", accountID, bookID).Order("created_at DESC, id DESC")
	if status != nil {
		if !validJobStatus(*status) {
			return nil, fmt.Errorf("%w: invalid job status", ErrValidation)
		}
		query = query.Where("status = ?", *status)
	}
	var jobs []types.FinanceIngestionJob
	if err := query.Find(&jobs).Error; err != nil {
		return nil, err
	}
	return jobs, nil
}

func (r *repository) ListJobsByKind(ctx context.Context, accountID uint, bookPublicID string, filter JobListFilter) ([]types.FinanceIngestionJob, error) {
	if !validJobKind(filter.Kind) || filter.Limit < 1 || filter.Limit > 50 {
		return nil, fmt.Errorf("%w: invalid job list filter", ErrValidation)
	}
	statuses := make([]types.FinanceIngestionJobStatus, 0, len(filter.Statuses))
	seen := make(map[types.FinanceIngestionJobStatus]struct{}, len(filter.Statuses))
	for _, status := range filter.Statuses {
		if !validJobStatus(status) {
			return nil, fmt.Errorf("%w: invalid job status", ErrValidation)
		}
		if _, ok := seen[status]; ok {
			continue
		}
		seen[status] = struct{}{}
		statuses = append(statuses, status)
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	query := r.db.WithContext(ctx).
		Where("account_id = ? AND book_id = ? AND kind = ?", accountID, bookID, filter.Kind).
		Order("created_at DESC, id DESC").
		Limit(filter.Limit)
	if len(statuses) != 0 {
		query = query.Where("status IN ?", statuses)
	}
	var jobs []types.FinanceIngestionJob
	if err := query.Find(&jobs).Error; err != nil {
		return nil, err
	}
	return jobs, nil
}

func (r *repository) LeaseJobs(ctx context.Context, workerID string, now, leaseUntil time.Time, limit int) ([]types.FinanceIngestionJob, error) {
	return r.leaseJobs(ctx, nil, workerID, now, leaseUntil, limit)
}

func (r *repository) LeaseJobsByKind(ctx context.Context, kind types.FinanceIngestionJobKind, workerID string, now, leaseUntil time.Time, limit int) ([]types.FinanceIngestionJob, error) {
	if !validJobKind(kind) {
		return nil, fmt.Errorf("%w: invalid job kind", ErrValidation)
	}
	return r.leaseJobs(ctx, &kind, workerID, now, leaseUntil, limit)
}

func (r *repository) leaseJobs(ctx context.Context, kind *types.FinanceIngestionJobKind, workerID string, now, leaseUntil time.Time, limit int) ([]types.FinanceIngestionJob, error) {
	if strings.TrimSpace(workerID) == "" || limit < 1 || !leaseUntil.After(now) {
		return nil, fmt.Errorf("%w: invalid job lease parameters", ErrValidation)
	}
	now = now.UTC()
	leaseUntil = leaseUntil.UTC()
	var leased []types.FinanceIngestionJob
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&types.FinanceIngestionJob{}).
			Where("((status = ? AND (next_attempt_at IS NULL OR next_attempt_at <= ?)) OR (status = ? AND lease_expires_at IS NOT NULL AND lease_expires_at <= ?))", types.FinanceIngestionJobStatusQueued, now, types.FinanceIngestionJobStatusProcessing, now).
			Order("created_at, id").Limit(limit)
		if kind != nil {
			query = query.Where("kind = ?", *kind)
		}
		if tx.Dialector.Name() == "postgres" {
			query = query.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})
		}
		var candidates []types.FinanceIngestionJob
		if err := query.Find(&candidates).Error; err != nil {
			return err
		}
		leased = make([]types.FinanceIngestionJob, 0, len(candidates))
		for _, candidate := range candidates {
			update := tx.Model(&types.FinanceIngestionJob{}).
				Where("id = ? AND ((status = ? AND (next_attempt_at IS NULL OR next_attempt_at <= ?)) OR (status = ? AND lease_expires_at IS NOT NULL AND lease_expires_at <= ?))", candidate.ID, types.FinanceIngestionJobStatusQueued, now, types.FinanceIngestionJobStatusProcessing, now)
			if kind != nil {
				update = update.Where("kind = ?", *kind)
			}
			result := update.
				Updates(map[string]any{
					"status":           types.FinanceIngestionJobStatusProcessing,
					"lease_owner":      workerID,
					"lease_expires_at": leaseUntil,
					"next_attempt_at":  nil,
					"attempt":          candidate.Attempt + 1,
					"updated_at":       now,
				})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				continue
			}
			candidate.Status = types.FinanceIngestionJobStatusProcessing
			candidate.LeaseOwner = workerID
			expires := leaseUntil
			candidate.LeaseExpiresAt = &expires
			candidate.NextAttemptAt = nil
			candidate.Attempt++
			candidate.UpdatedAt = now
			leased = append(leased, candidate)
		}
		return nil
	})
	return leased, err
}

func (r *repository) RenewJobLease(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, leaseUntil time.Time) error {
	if strings.TrimSpace(workerID) == "" || !leaseUntil.After(now) {
		return fmt.Errorf("%w: invalid job lease parameters", ErrValidation)
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	now = now.UTC()
	leaseUntil = leaseUntil.UTC()
	result := r.db.WithContext(ctx).Model(&types.FinanceIngestionJob{}).
		Where("account_id = ? AND book_id = ? AND public_id = ? AND status = ? AND lease_owner = ? AND lease_expires_at > ?", accountID, bookID, publicID, types.FinanceIngestionJobStatusProcessing, workerID, now).
		Updates(map[string]any{"lease_expires_at": leaseUntil, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrLeaseLost
	}
	return nil
}

func (r *repository) ScheduleJobRetry(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, nextAttemptAt time.Time) error {
	if strings.TrimSpace(workerID) == "" || !nextAttemptAt.After(now) {
		return fmt.Errorf("%w: invalid job retry parameters", ErrValidation)
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	now = now.UTC()
	nextAttemptAt = nextAttemptAt.UTC()
	result := r.db.WithContext(ctx).Model(&types.FinanceIngestionJob{}).
		Where("account_id = ? AND book_id = ? AND public_id = ? AND status = ? AND lease_owner = ? AND lease_expires_at > ?", accountID, bookID, publicID, types.FinanceIngestionJobStatusProcessing, workerID, now).
		Updates(map[string]any{
			"status":           types.FinanceIngestionJobStatusQueued,
			"lease_owner":      "",
			"lease_expires_at": nil,
			"next_attempt_at":  nextAttemptAt,
			"error_code":       "",
			"error_message":    "",
			"updated_at":       now,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrLeaseLost
	}
	return nil
}

func (r *repository) UpdateJobProgress(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, progress int, now time.Time) error {
	if progress < 0 || progress > 100 {
		return fmt.Errorf("%w: progress must be between 0 and 100", ErrValidation)
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	now = now.UTC()
	result := r.db.WithContext(ctx).Model(&types.FinanceIngestionJob{}).
		Where("account_id = ? AND book_id = ? AND public_id = ? AND status = ? AND lease_owner = ? AND lease_expires_at > ?", accountID, bookID, publicID, types.FinanceIngestionJobStatusProcessing, workerID, now).
		Updates(map[string]any{"progress": progress, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrLeaseLost
	}
	return nil
}

func (r *repository) MarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) error {
	return r.finishLeasedJob(ctx, accountID, bookPublicID, publicID, workerID, types.FinanceIngestionJobStatusNeedsReview, "", "", now)
}

func (r *repository) CompleteJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) error {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	now = now.UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		job, err := r.getJobForUpdate(ctx, tx, accountID, bookID, publicID)
		if err != nil {
			return err
		}
		if job.Status == types.FinanceIngestionJobStatusNeedsReview && strings.TrimSpace(workerID) == "" {
			return tx.Model(job).Updates(map[string]any{
				"status":           types.FinanceIngestionJobStatusCompleted,
				"progress":         100,
				"lease_owner":      "",
				"lease_expires_at": nil,
				"next_attempt_at":  nil,
				"error_code":       "",
				"error_message":    "",
				"updated_at":       now,
			}).Error
		}
		if job.Status != types.FinanceIngestionJobStatusProcessing || workerID == "" || job.LeaseOwner != workerID || job.LeaseExpiresAt == nil || !job.LeaseExpiresAt.After(now) {
			return ErrLeaseLost
		}
		return tx.Model(job).Updates(map[string]any{
			"status":           types.FinanceIngestionJobStatusCompleted,
			"progress":         100,
			"lease_owner":      "",
			"lease_expires_at": nil,
			"next_attempt_at":  nil,
			"error_code":       "",
			"error_message":    "",
			"updated_at":       now,
		}).Error
	})
}

func (r *repository) FailJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID, errorCode, errorMessage string, now time.Time) error {
	if strings.TrimSpace(errorCode) == "" || len(errorCode) > 64 || len(errorMessage) > 512 {
		return fmt.Errorf("%w: invalid job error", ErrValidation)
	}
	return r.finishLeasedJob(ctx, accountID, bookPublicID, publicID, workerID, types.FinanceIngestionJobStatusFailed, errorCode, errorMessage, now)
}

func (r *repository) FailLeasedJob(ctx context.Context, accountID uint, publicID, workerID, errorCode, errorMessage string, now time.Time) error {
	if accountID == 0 || strings.TrimSpace(publicID) == "" || strings.TrimSpace(workerID) == "" || strings.TrimSpace(errorCode) == "" || len(errorCode) > 64 || len(errorMessage) > 512 {
		return fmt.Errorf("%w: invalid leased job failure", ErrValidation)
	}
	result := r.db.WithContext(ctx).Model(&types.FinanceIngestionJob{}).
		Where("account_id = ? AND public_id = ? AND status = ? AND lease_owner = ?", accountID, publicID, types.FinanceIngestionJobStatusProcessing, workerID).
		Updates(map[string]any{
			"status":           types.FinanceIngestionJobStatusFailed,
			"progress":         100,
			"lease_owner":      "",
			"lease_expires_at": nil,
			"next_attempt_at":  nil,
			"error_code":       errorCode,
			"error_message":    errorMessage,
			"updated_at":       now.UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrLeaseLost
	}
	return nil
}

func (r *repository) CancelJob(ctx context.Context, accountID uint, bookPublicID, publicID string, now time.Time) error {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	now = now.UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		job, err := r.getJobForUpdate(ctx, tx, accountID, bookID, publicID)
		if err != nil {
			return err
		}
		switch job.Status {
		case types.FinanceIngestionJobStatusQueued, types.FinanceIngestionJobStatusProcessing, types.FinanceIngestionJobStatusNeedsReview:
			return tx.Model(job).Updates(map[string]any{
				"status":           types.FinanceIngestionJobStatusCancelled,
				"lease_owner":      "",
				"lease_expires_at": nil,
				"next_attempt_at":  nil,
				"updated_at":       now,
			}).Error
		default:
			return ErrInvalidState
		}
	})
}

func (r *repository) finishLeasedJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, status types.FinanceIngestionJobStatus, errorCode, errorMessage string, now time.Time) error {
	if workerID == "" || !validJobStatus(status) || (status != types.FinanceIngestionJobStatusNeedsReview && status != types.FinanceIngestionJobStatusFailed) {
		return fmt.Errorf("%w: invalid job completion state", ErrValidation)
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	now = now.UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		job, err := r.getJobForUpdate(ctx, tx, accountID, bookID, publicID)
		if err != nil {
			return err
		}
		if job.Status != types.FinanceIngestionJobStatusProcessing || job.LeaseOwner != workerID || job.LeaseExpiresAt == nil || !job.LeaseExpiresAt.After(now) {
			return ErrLeaseLost
		}
		updates := map[string]any{
			"status":           status,
			"progress":         100,
			"lease_owner":      "",
			"lease_expires_at": nil,
			"next_attempt_at":  nil,
			"error_code":       errorCode,
			"error_message":    errorMessage,
			"updated_at":       now,
		}
		return tx.Model(job).Updates(updates).Error
	})
}

func (r *repository) CreateDraft(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, input DraftInput) (*types.FinanceIngestionDraft, error) {
	if strings.TrimSpace(workerID) == "" {
		return nil, fmt.Errorf("%w: worker ID is required for draft creation", ErrValidation)
	}
	if err := validateDraftInput(input); err != nil {
		return nil, err
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	var draft *types.FinanceIngestionDraft
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		job, err := r.getJobForUpdate(ctx, tx, accountID, bookID, jobPublicID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		if job.Status != types.FinanceIngestionJobStatusProcessing || job.LeaseOwner != workerID || job.LeaseExpiresAt == nil || !job.LeaseExpiresAt.After(now) {
			return ErrLeaseLost
		}
		if err := r.validateDraftReferences(ctx, tx, bookID, input); err != nil {
			return err
		}
		created := newDraft(job.ID, accountID, bookID, input, now)
		draft = &created
		return tx.Create(draft).Error
	})
	if err != nil {
		return nil, err
	}
	return draft, nil
}

func (r *repository) ReplaceDraftsAndMarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, inputs []DraftInput, now time.Time) ([]types.FinanceIngestionDraft, error) {
	if strings.TrimSpace(workerID) == "" || len(inputs) == 0 {
		return nil, fmt.Errorf("%w: worker ID and at least one draft are required", ErrValidation)
	}
	for _, input := range inputs {
		if err := validateDraftInput(input); err != nil {
			return nil, err
		}
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	now = now.UTC()
	drafts := make([]types.FinanceIngestionDraft, 0, len(inputs))
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		job, err := r.getJobForUpdate(ctx, tx, accountID, bookID, jobPublicID)
		if err != nil {
			return err
		}
		if job.Status != types.FinanceIngestionJobStatusProcessing || job.LeaseOwner != workerID || job.LeaseExpiresAt == nil || !job.LeaseExpiresAt.After(now) {
			return ErrLeaseLost
		}
		for _, input := range inputs {
			if err := r.validateDraftReferences(ctx, tx, bookID, input); err != nil {
				return err
			}
		}
		if err := tx.WithContext(ctx).
			Where("account_id = ? AND book_id = ? AND job_id = ?", accountID, bookID, job.ID).
			Delete(&types.FinanceIngestionDraft{}).Error; err != nil {
			return err
		}
		for _, input := range inputs {
			if job.Kind == types.FinanceIngestionJobKindRecognition && input.OccurredAt != nil && input.DuplicateOf == nil && strings.TrimSpace(input.Merchant) != "" {
				at := input.OccurredAt.UTC()
				var match struct{ PublicID string }
				err := tx.Table("finance_transactions").Select("public_id").
					Where("book_id=? AND deleted_at IS NULL AND kind=? AND merchant=? AND amount_fen=?", bookID, input.Kind, strings.TrimSpace(input.Merchant), input.AmountFen).
					Where("occurred_at BETWEEN ? AND ?", at.Add(-5*time.Minute), at.Add(5*time.Minute)).
					Order("occurred_at DESC, public_id DESC").Limit(1).Find(&match).Error
				if err != nil {
					return err
				}
				if match.PublicID != "" {
					input.DuplicateOf = &match.PublicID
				}
			}
			if input.DuplicateOf != nil {
				input.Selected = false
			}
			drafts = append(drafts, newDraft(job.ID, accountID, bookID, input, now))
		}
		if err := tx.WithContext(ctx).Create(&drafts).Error; err != nil {
			return err
		}
		return tx.WithContext(ctx).Model(job).Updates(map[string]any{
			"status":           types.FinanceIngestionJobStatusNeedsReview,
			"progress":         100,
			"lease_owner":      "",
			"lease_expires_at": nil,
			"next_attempt_at":  nil,
			"error_code":       "",
			"error_message":    "",
			"updated_at":       now,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return drafts, nil
}

func (r *repository) GetDraft(ctx context.Context, accountID uint, bookPublicID, publicID string) (*types.FinanceIngestionDraft, error) {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	return r.getDraft(ctx, r.db, accountID, bookID, publicID)
}

func (r *repository) ListDrafts(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) ([]types.FinanceIngestionDraft, error) {
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	job, err := r.getJob(ctx, r.db, accountID, bookID, jobPublicID)
	if err != nil {
		return nil, err
	}
	var drafts []types.FinanceIngestionDraft
	if err := r.db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND job_id = ?", accountID, bookID, job.ID).Order("id").Find(&drafts).Error; err != nil {
		return nil, err
	}
	return drafts, nil
}

func (r *repository) UpdateDraft(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64, input DraftInput) (*types.FinanceIngestionDraft, error) {
	if expectedVersion < 1 {
		return nil, fmt.Errorf("%w: draft version must be positive", ErrValidation)
	}
	if err := validateDraftInput(input); err != nil {
		return nil, err
	}
	bookID, err := r.authorizeBook(ctx, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	draft, err := r.getDraft(ctx, r.db, accountID, bookID, publicID)
	if err != nil {
		return nil, err
	}
	var job types.FinanceIngestionJob
	if err := r.db.WithContext(ctx).Where("id = ? AND account_id = ? AND book_id = ?", draft.JobID, accountID, bookID).First(&job).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if job.Status == types.FinanceIngestionJobStatusCompleted || job.Status == types.FinanceIngestionJobStatusCancelled {
		return nil, ErrInvalidState
	}
	if err := r.validateDraftReferences(ctx, r.db, bookID, input); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).Model(&types.FinanceIngestionDraft{}).
		Where("id = ? AND account_id = ? AND book_id = ? AND version = ?", draft.ID, accountID, bookID, expectedVersion).
		Updates(map[string]any{
			"kind":                          input.Kind,
			"merchant":                      input.Merchant,
			"note":                          input.Note,
			"amount_fen":                    input.AmountFen,
			"occurred_at":                   utcTimePtr(input.OccurredAt),
			"account_public_id":             input.AccountPublicID,
			"destination_account_public_id": input.DestinationAccountPublicID,
			"category_public_id":            input.CategoryPublicID,
			"suggested_category_name":       input.SuggestedCategoryName,
			"statement_public_id":           input.StatementPublicID,
			"confidence_bps":                input.ConfidenceBPS,
			"duplicate_of":                  copyStringPtr(input.DuplicateOf),
			"selected":                      input.Selected,
			"version":                       expectedVersion + 1,
			"updated_at":                    now,
		})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrConflict
	}
	return r.getDraft(ctx, r.db, accountID, bookID, publicID)
}

func (r *repository) authorizeBook(ctx context.Context, accountID uint, bookPublicID string, write bool) (uint, error) {
	if accountID == 0 || strings.TrimSpace(bookPublicID) == "" {
		return 0, fmt.Errorf("%w: account and book are required", ErrValidation)
	}
	roles := []string{"owner", "editor", "viewer"}
	if write {
		roles = []string{"owner", "editor"}
	}
	var row struct {
		ID uint
	}
	err := r.db.WithContext(ctx).Table("finance_books AS b").
		Select("b.id").
		Joins("JOIN finance_book_members AS m ON m.book_id = b.id AND m.account_id = ?", accountID).
		Where("b.public_id = ? AND m.role IN ?", bookPublicID, roles).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrForbidden
	}
	if err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (r *repository) getJob(ctx context.Context, db *gorm.DB, accountID, bookID uint, publicID string) (*types.FinanceIngestionJob, error) {
	var job types.FinanceIngestionJob
	err := db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND public_id = ?", accountID, bookID, publicID).First(&job).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *repository) getJobForUpdate(ctx context.Context, db *gorm.DB, accountID, bookID uint, publicID string) (*types.FinanceIngestionJob, error) {
	if db.Dialector.Name() == "sqlite" {
		if err := db.WithContext(ctx).Model(&types.FinanceIngestionJob{}).
			Where("account_id = ? AND book_id = ? AND public_id = ?", accountID, bookID, publicID).
			UpdateColumn("updated_at", gorm.Expr("updated_at")).Error; err != nil {
			return nil, err
		}
	}
	query := db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND public_id = ?", accountID, bookID, publicID)
	if db.Dialector.Name() != "sqlite" {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var job types.FinanceIngestionJob
	err := query.First(&job).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *repository) getDraft(ctx context.Context, db *gorm.DB, accountID, bookID uint, publicID string) (*types.FinanceIngestionDraft, error) {
	var draft types.FinanceIngestionDraft
	err := db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND public_id = ?", accountID, bookID, publicID).First(&draft).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &draft, nil
}

func (r *repository) validateDraftReferences(ctx context.Context, db *gorm.DB, bookID uint, input DraftInput) error {
	if input.AccountPublicID != "" {
		var account struct{ ID uint }
		if err := db.WithContext(ctx).Table("finance_accounts").Select("id").Where("book_id = ? AND public_id = ?", bookID, input.AccountPublicID).First(&account).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: account public ID is not in this book", ErrValidation)
		} else if err != nil {
			return err
		}
	}
	if input.DestinationAccountPublicID != "" {
		var account struct{ ID uint }
		if err := db.WithContext(ctx).Table("finance_accounts").Select("id").Where("book_id = ? AND public_id = ?", bookID, input.DestinationAccountPublicID).First(&account).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: destination account public ID is not in this book", ErrValidation)
		} else if err != nil {
			return err
		}
	}
	if input.CategoryPublicID != "" {
		var category struct{ ID uint }
		if err := db.WithContext(ctx).Table("finance_categories").Select("id").Where("book_id = ? AND public_id = ?", bookID, input.CategoryPublicID).First(&category).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: category public ID is not in this book", ErrValidation)
		} else if err != nil {
			return err
		}
	}
	if input.StatementPublicID != "" {
		var statement struct{ ID uint }
		if err := db.WithContext(ctx).Table("finance_credit_card_statements").Select("id").Where("book_id = ? AND public_id = ?", bookID, input.StatementPublicID).First(&statement).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: statement public ID is not in this book", ErrValidation)
		} else if err != nil {
			return err
		}
	}
	return nil
}

func validateObjectInput(input ObjectInput) error {
	if !validStorageKey(input.StorageKey) || len(input.MIMEType) == 0 || len(input.MIMEType) > 128 {
		return fmt.Errorf("%w: invalid object metadata", ErrValidation)
	}
	if input.SizeBytes <= 0 || input.SizeBytes > maxIngestionSizeBytes {
		return fmt.Errorf("%w: object size must be between 1 and 10 MiB", ErrValidation)
	}
	if !validSHA256(input.SHA256) {
		return fmt.Errorf("%w: object SHA-256 is invalid", ErrValidation)
	}
	return nil
}

func validateJobInput(input CreateJobInput) error {
	if !validJobKind(input.Kind) {
		return fmt.Errorf("%w: invalid job kind", ErrValidation)
	}
	if input.Source != "" && !validRecognitionSource(input.Source) {
		return fmt.Errorf("%w: invalid recognition source", ErrValidation)
	}
	if input.Kind == types.FinanceIngestionJobKindImport && input.Source != "" {
		return fmt.Errorf("%w: import jobs cannot have a recognition source", ErrValidation)
	}
	if input.StorageKey != "" && !validStorageKey(input.StorageKey) {
		return fmt.Errorf("%w: invalid job storage key", ErrValidation)
	}
	if input.SHA256 != "" && !validSHA256(input.SHA256) {
		return fmt.Errorf("%w: invalid job SHA-256", ErrValidation)
	}
	if (input.StorageKey == "") != (input.SHA256 == "") {
		return fmt.Errorf("%w: job storage key and SHA-256 must be provided together", ErrValidation)
	}
	return nil
}

func validateDraftInput(input DraftInput) error {
	if !validTransactionKind(input.Kind) || utf8.RuneCountInString(input.Merchant) > 128 || utf8.RuneCountInString(input.Note) > 512 || utf8.RuneCountInString(input.SuggestedCategoryName) > 64 || input.AmountFen < 0 || input.ConfidenceBPS < 0 || input.ConfidenceBPS > 10000 {
		return fmt.Errorf("%w: invalid draft fields", ErrValidation)
	}
	if input.SuggestedCategoryName != "" && input.Kind != types.FinanceTransactionKindExpense && input.Kind != types.FinanceTransactionKindRefund {
		return fmt.Errorf("%w: only expense or refund drafts can suggest a category", ErrValidation)
	}
	if input.AccountPublicID != "" && len(input.AccountPublicID) > 36 || input.DestinationAccountPublicID != "" && len(input.DestinationAccountPublicID) > 36 || input.CategoryPublicID != "" && len(input.CategoryPublicID) > 36 || input.StatementPublicID != "" && len(input.StatementPublicID) > 36 {
		return fmt.Errorf("%w: invalid draft public ID", ErrValidation)
	}
	if input.DuplicateOf != nil && len(*input.DuplicateOf) > 36 {
		return fmt.Errorf("%w: invalid duplicate public ID", ErrValidation)
	}
	return nil
}

func validTransactionKind(kind types.FinanceTransactionKind) bool {
	switch kind {
	case types.FinanceTransactionKindExpense, types.FinanceTransactionKindIncome, types.FinanceTransactionKindTransfer, types.FinanceTransactionKindRepayment, types.FinanceTransactionKindRefund:
		return true
	default:
		return false
	}
}

func validJobKind(kind types.FinanceIngestionJobKind) bool {
	return kind == types.FinanceIngestionJobKindRecognition || kind == types.FinanceIngestionJobKindImport
}

func validRecognitionSource(source types.FinanceIngestionJobSource) bool {
	return source == types.FinanceIngestionJobSourceScreenshot || source == types.FinanceIngestionJobSourceCamera || source == types.FinanceIngestionJobSourceClipboard
}

func validJobStatus(status types.FinanceIngestionJobStatus) bool {
	switch status {
	case types.FinanceIngestionJobStatusQueued, types.FinanceIngestionJobStatusProcessing, types.FinanceIngestionJobStatusNeedsReview, types.FinanceIngestionJobStatusCompleted, types.FinanceIngestionJobStatusFailed, types.FinanceIngestionJobStatusCancelled:
		return true
	default:
		return false
	}
}

func validStorageKey(key string) bool {
	if len(key) != 64 {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil && key == strings.ToLower(key)
}

func validSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil && value == strings.ToLower(value)
}

func utcTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	result := value.UTC()
	return &result
}

func copyStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	result := *value
	return &result
}

func newDraft(jobID, accountID, bookID uint, input DraftInput, now time.Time) types.FinanceIngestionDraft {
	return types.FinanceIngestionDraft{
		PublicID:                   newPublicID(),
		JobID:                      jobID,
		AccountID:                  accountID,
		BookID:                     bookID,
		Kind:                       input.Kind,
		Merchant:                   input.Merchant,
		Note:                       input.Note,
		AmountFen:                  input.AmountFen,
		OccurredAt:                 utcTimePtr(input.OccurredAt),
		AccountPublicID:            input.AccountPublicID,
		DestinationAccountPublicID: input.DestinationAccountPublicID,
		CategoryPublicID:           input.CategoryPublicID,
		SuggestedCategoryName:      input.SuggestedCategoryName,
		StatementPublicID:          input.StatementPublicID,
		ConfidenceBPS:              input.ConfidenceBPS,
		DuplicateOf:                copyStringPtr(input.DuplicateOf),
		Selected:                   input.Selected,
		Version:                    1,
		CreatedAt:                  now,
		UpdatedAt:                  now,
	}
}

func newPublicID() string {
	value, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return value.String()
}
