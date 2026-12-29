package financereporting

import (
	"context"
	"go.opentelemetry.io/otel/trace"
)

type tracingService struct {
	Service
	tracer trace.Tracer
}

func NewTracing(t trace.Tracer) func(Service) Service {
	return func(n Service) Service { return &tracingService{Service: n, tracer: t} }
}
func (t *tracingService) Home(c context.Context, id uint, b string) (*HomeSnapshot, error) {
	c, s := t.tracer.Start(c, "financereporting.Home")
	defer s.End()
	return t.Service.Home(c, id, b)
}
