package financeimport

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

func (r *tracingRepository) FindDuplicate(ctx context.Context, request DuplicateRequest) (string, error) {
	ctx, span := r.tracer.Start(ctx, "financeimport.FindDuplicate")
	defer span.End()
	return r.Repository.FindDuplicate(ctx, request)
}
