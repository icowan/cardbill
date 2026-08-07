package financesession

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
func (t *tracingService) Login(ctx context.Context, req LoginRequest) (*SessionResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financesession.Login")
	defer span.End()
	return t.Service.Login(ctx, req)
}
