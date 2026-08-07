package financerecognition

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
		if tracer == nil {
			return next
		}
		return &tracingService{Service: next, tracer: tracer}
	}
}

func (t *tracingService) CreateJob(ctx context.Context, accountID uint, bookID string, input CreateInput) (*JobResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financerecognition.CreateJob")
	defer span.End()
	return t.Service.CreateJob(ctx, accountID, bookID, input)
}

func (t *tracingService) GetJob(ctx context.Context, accountID uint, bookID, jobID string) (*JobResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financerecognition.GetJob")
	defer span.End()
	return t.Service.GetJob(ctx, accountID, bookID, jobID)
}

func (t *tracingService) CancelJob(ctx context.Context, accountID uint, bookID, jobID string) (*JobResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financerecognition.CancelJob")
	defer span.End()
	return t.Service.CancelJob(ctx, accountID, bookID, jobID)
}

func (t *tracingService) UpdateDraft(ctx context.Context, accountID uint, bookID, jobID, draftID string, patch DraftPatchRequest) (*DraftResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financerecognition.UpdateDraft")
	defer span.End()
	return t.Service.UpdateDraft(ctx, accountID, bookID, jobID, draftID, patch)
}

func (t *tracingService) Confirm(ctx context.Context, accountID uint, bookID, jobID string, request ConfirmRequest) (*ConfirmResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financerecognition.Confirm")
	defer span.End()
	return t.Service.Confirm(ctx, accountID, bookID, jobID, request)
}
