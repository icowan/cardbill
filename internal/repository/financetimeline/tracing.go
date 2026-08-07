package financetimeline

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
		return &tracingRepository{Repository: next, tracer: tracer}
	}
}

func (t *tracingRepository) ListCalendar(ctx context.Context, accountID uint, bookPublicID, month string) (*Result, error) {
	ctx, span := t.tracer.Start(ctx, "financetimeline.ListCalendar")
	defer span.End()
	return t.Repository.ListCalendar(ctx, accountID, bookPublicID, month)
}

func (t *tracingRepository) ListTimeline(ctx context.Context, accountID uint, bookPublicID, from, to string, types []string) (*Result, error) {
	ctx, span := t.tracer.Start(ctx, "financetimeline.ListTimeline")
	defer span.End()
	return t.Repository.ListTimeline(ctx, accountID, bookPublicID, from, to, types)
}
