package financebook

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
func (t *tracingService) List(ctx context.Context, accountID uint) ([]BookResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financebook.List")
	span.SetAttributes()
	defer span.End()
	return t.Service.List(ctx, accountID)
}
