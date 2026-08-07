package financecapability

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

type tracingService struct {
	Service
	tracer trace.Tracer
}

func NewTracing(tracer trace.Tracer) func(Service) Service {
	return func(next Service) Service {
		return &tracingService{Service: next, tracer: tracer}
	}
}

func (s *tracingService) Get(ctx context.Context) (*Response, error) {
	ctx, span := s.tracer.Start(ctx, "financecapability.Get")
	defer span.End()
	return s.Service.Get(ctx)
}
