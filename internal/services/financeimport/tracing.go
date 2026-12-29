package financeimport

import (
	"context"
	"errors"

	"github.com/icowan/cardbill/internal/repository/types"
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

func (t *tracingService) span(ctx context.Context, name string) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, "financeimport."+name)
}

func finishImportSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(errors.New("finance import operation failed"))
	}
	span.End()
}

func (t *tracingService) Create(ctx context.Context, accountID uint, bookID string, request CreateRequest) (result *JobResponse, err error) {
	ctx, span := t.span(ctx, "Create")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.Create(ctx, accountID, bookID, request)
}

func (t *tracingService) GetJob(ctx context.Context, accountID uint, bookID, jobID string) (result *JobResponse, err error) {
	ctx, span := t.span(ctx, "GetJob")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.GetJob(ctx, accountID, bookID, jobID)
}

func (t *tracingService) Preview(ctx context.Context, accountID uint, bookID, jobID string) (result *PreviewResponse, err error) {
	ctx, span := t.span(ctx, "Preview")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.Preview(ctx, accountID, bookID, jobID)
}

func (t *tracingService) UpdateMapping(ctx context.Context, accountID uint, bookID, jobID string, request MappingRequest) (result *PreviewResponse, err error) {
	ctx, span := t.span(ctx, "UpdateMapping")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.UpdateMapping(ctx, accountID, bookID, jobID, request)
}

func (t *tracingService) Confirm(ctx context.Context, accountID uint, bookID, jobID string, request ConfirmRequest) (result *ConfirmResponse, err error) {
	ctx, span := t.span(ctx, "Confirm")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.Confirm(ctx, accountID, bookID, jobID, request)
}

func (t *tracingService) Cancel(ctx context.Context, accountID uint, bookID, jobID string) (err error) {
	ctx, span := t.span(ctx, "Cancel")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.Cancel(ctx, accountID, bookID, jobID)
}

func (t *tracingService) ProcessLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID string) (err error) {
	ctx, span := t.span(ctx, "ProcessLeasedJob")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.ProcessLeasedJob(ctx, job, book, workerID)
}

func (t *tracingService) FailLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID, errorCode, errorMessage string) (err error) {
	ctx, span := t.span(ctx, "FailLeasedJob")
	defer func() { finishImportSpan(span, err) }()
	return t.Service.FailLeasedJob(ctx, job, book, workerID, errorCode, errorMessage)
}
