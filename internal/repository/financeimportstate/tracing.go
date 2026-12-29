package financeimportstate

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

type tracingRepository struct {
	Repository
	tracer trace.Tracer
}

func NewTracing(tracer trace.Tracer) func(Repository) Repository {
	return func(next Repository) Repository {
		if tracer == nil {
			return next
		}
		return &tracingRepository{Repository: next, tracer: tracer}
	}
}

func (r *tracingRepository) Load(ctx context.Context, accountID uint, bookID, jobID string) (State, error) {
	ctx, span := r.tracer.Start(ctx, "financeimportstate.Load")
	defer span.End()
	return r.Repository.Load(ctx, accountID, bookID, jobID)
}

func (r *tracingRepository) Save(ctx context.Context, accountID uint, bookID, jobID string, state State) error {
	ctx, span := r.tracer.Start(ctx, "financeimportstate.Save")
	defer span.End()
	return r.Repository.Save(ctx, accountID, bookID, jobID, state)
}

func (r *tracingRepository) Delete(ctx context.Context, accountID uint, bookID, jobID string) error {
	ctx, span := r.tracer.Start(ctx, "financeimportstate.Delete")
	defer span.End()
	return r.Repository.Delete(ctx, accountID, bookID, jobID)
}
