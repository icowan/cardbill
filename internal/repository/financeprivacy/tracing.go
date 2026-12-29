package financeprivacy

import (
	"context"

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

func (t *tracingRepository) Get(ctx context.Context, accountID uint) (*types.FinancePrivacyPreference, error) {
	ctx, span := t.tracer.Start(ctx, "financeprivacy.repository.Get")
	defer span.End()
	return t.Repository.Get(ctx, accountID)
}

func (t *tracingRepository) Upsert(ctx context.Context, accountID uint, originalImageRetention string, analyticsConsent bool) (*types.FinancePrivacyPreference, error) {
	ctx, span := t.tracer.Start(ctx, "financeprivacy.repository.Upsert")
	defer span.End()
	return t.Repository.Upsert(ctx, accountID, originalImageRetention, analyticsConsent)
}
