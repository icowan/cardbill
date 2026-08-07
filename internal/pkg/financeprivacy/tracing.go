package financeprivacy

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

type tracingService struct {
	Service
	tracer trace.Tracer
}

func NewTracing(tracer trace.Tracer) func(Service) Service {
	return func(next Service) Service { return &tracingService{Service: next, tracer: tracer} }
}

func (t *tracingService) Get(ctx context.Context, accountID uint) (*Preferences, error) {
	ctx, span := t.tracer.Start(ctx, "financeprivacy.Get")
	defer span.End()
	return t.Service.Get(ctx, accountID)
}

func (t *tracingService) Update(ctx context.Context, accountID uint, req UpdateRequest) (*Preferences, error) {
	ctx, span := t.tracer.Start(ctx, "financeprivacy.Update")
	defer span.End()
	return t.Service.Update(ctx, accountID, req)
}
