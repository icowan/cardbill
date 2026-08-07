package financenotification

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

func (t *tracingService) span(ctx context.Context, name string) (context.Context, func()) {
	ctx, span := t.tracer.Start(ctx, "financenotification."+name)
	return ctx, func() { span.End() }
}
func (t *tracingService) Get(ctx context.Context, accountID uint, bookID string) (*PreferencesResponse, error) {
	ctx, done := t.span(ctx, "Get")
	defer done()
	return t.Service.Get(ctx, accountID, bookID)
}
func (t *tracingService) Update(ctx context.Context, accountID uint, bookID string, req PreferencesRequest) (*PreferencesResponse, error) {
	ctx, done := t.span(ctx, "Update")
	defer done()
	return t.Service.Update(ctx, accountID, bookID, req)
}
func (t *tracingService) Authorize(ctx context.Context, accountID uint, req AuthorizeRequest) (*AuthorizationResponse, error) {
	ctx, done := t.span(ctx, "Authorize")
	defer done()
	return t.Service.Authorize(ctx, accountID, req)
}
