package financetimeline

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

func (t *tracingService) Calendar(ctx context.Context, accountID uint, bookPublicID, month string) (res *CalendarResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financetimeline.Calendar")
	defer func() {
		if err != nil {
			span.RecordError(err)
		}
		span.End()
	}()
	return t.Service.Calendar(ctx, accountID, bookPublicID, month)
}

func (t *tracingService) Timeline(ctx context.Context, accountID uint, bookPublicID, from, to string, types []string) (res *TimelineResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financetimeline.Timeline")
	defer func() {
		if err != nil {
			span.RecordError(err)
		}
		span.End()
	}()
	return t.Service.Timeline(ctx, accountID, bookPublicID, from, to, types)
}
