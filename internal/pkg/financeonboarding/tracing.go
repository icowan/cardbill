package financeonboarding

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

func (t *tracingService) Complete(ctx context.Context, accountID uint, idempotencyKey, bodyHash string, req CompleteRequest) (*CompleteResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financeonboarding.Complete")
	defer span.End()
	return t.Service.Complete(ctx, accountID, idempotencyKey, bodyHash, req)
}
