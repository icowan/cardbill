package financeexport

import (
	"context"
	"time"

	"github.com/icowan/cardbill/internal/repository/types"
	"go.opentelemetry.io/otel/trace"
)

type tracingRepository struct {
	Repository
	tracer trace.Tracer
}

func NewTracing(tracer trace.Tracer) func(Repository) Repository {
	return func(next Repository) Repository { return &tracingRepository{Repository: next, tracer: tracer} }
}

func (t *tracingRepository) Create(ctx context.Context, accountID uint, input CreateInput, now time.Time) (*types.FinanceExportTask, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.Create")
	defer span.End()
	return t.Repository.Create(ctx, accountID, input, now)
}

func (t *tracingRepository) Get(ctx context.Context, accountID uint, publicID string, now time.Time) (*types.FinanceExportTask, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.Get")
	defer span.End()
	return t.Repository.Get(ctx, accountID, publicID, now)
}

func (t *tracingRepository) GetByID(ctx context.Context, publicID string, now time.Time) (*types.FinanceExportTask, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.GetByID")
	defer span.End()
	return t.Repository.GetByID(ctx, publicID, now)
}

func (t *tracingRepository) ListPreparing(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.ListPreparing")
	defer span.End()
	return t.Repository.ListPreparing(ctx, now, limit)
}

func (t *tracingRepository) ListPreparingPage(ctx context.Context, now time.Time, cursor PreparingCursor, limit int) ([]types.FinanceExportTask, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.ListPreparingPage")
	defer span.End()
	return t.Repository.ListPreparingPage(ctx, now, cursor, limit)
}

func (t *tracingRepository) ListExpired(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.ListExpired")
	defer span.End()
	return t.Repository.ListExpired(ctx, now, limit)
}

func (t *tracingRepository) MarkReady(ctx context.Context, publicID, objectKey string, readyAt time.Time) error {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.MarkReady")
	defer span.End()
	return t.Repository.MarkReady(ctx, publicID, objectKey, readyAt)
}

func (t *tracingRepository) MarkFailed(ctx context.Context, publicID, message string, failedAt time.Time) error {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.MarkFailed")
	defer span.End()
	return t.Repository.MarkFailed(ctx, publicID, message, failedAt)
}

func (t *tracingRepository) MarkExpired(ctx context.Context, publicID string, expiredAt time.Time) error {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.MarkExpired")
	defer span.End()
	return t.Repository.MarkExpired(ctx, publicID, expiredAt)
}

func (t *tracingRepository) GenerateDownloadToken(ctx context.Context, accountID uint, publicID string, now time.Time) (string, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.GenerateDownloadToken")
	defer span.End()
	return t.Repository.GenerateDownloadToken(ctx, accountID, publicID, now)
}

func (t *tracingRepository) ConsumeDownloadToken(ctx context.Context, accountID uint, publicID, tokenHash string, now time.Time) (*types.FinanceExportTask, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.ConsumeDownloadToken")
	defer span.End()
	return t.Repository.ConsumeDownloadToken(ctx, accountID, publicID, tokenHash, now)
}

func (t *tracingRepository) BuildProfile(ctx context.Context, accountID uint) (*Snapshot, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.BuildProfile")
	defer span.End()
	return t.Repository.BuildProfile(ctx, accountID)
}

func (t *tracingRepository) BuildBook(ctx context.Context, accountID uint, bookPublicID string) (*Snapshot, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.BuildBook")
	defer span.End()
	return t.Repository.BuildBook(ctx, accountID, bookPublicID)
}

func (t *tracingRepository) BuildBookByID(ctx context.Context, accountID, bookID uint) (*Snapshot, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.repository.BuildBookByID")
	defer span.End()
	return t.Repository.BuildBookByID(ctx, accountID, bookID)
}
