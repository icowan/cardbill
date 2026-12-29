package financerecognition

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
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

func (t *tracingService) CreateJob(ctx context.Context, accountID uint, bookID string, input CreateInput) (result *JobResponse, err error) {
	ctx, span := t.start(ctx, "financerecognition.CreateJob", accountID, bookID)
	defer func() { finishRecognitionSpan(span, err) }()
	return t.Service.CreateJob(ctx, accountID, bookID, input)
}

func (t *tracingService) ListJobs(ctx context.Context, accountID uint, bookID string, request ListJobsRequest) (result []JobSummaryResponse, err error) {
	ctx, span := t.start(ctx, "financerecognition.ListJobs", accountID, bookID, attribute.Int("recognition.limit", request.Limit), attribute.Int("recognition.status_count", len(request.Statuses)))
	defer func() { finishRecognitionSpan(span, err) }()
	return t.Service.ListJobs(ctx, accountID, bookID, request)
}

func (t *tracingService) GetJob(ctx context.Context, accountID uint, bookID, jobID string) (result *JobResponse, err error) {
	ctx, span := t.start(ctx, "financerecognition.GetJob", accountID, bookID, attribute.String("recognition.job_id", jobID))
	defer func() { finishRecognitionSpan(span, err) }()
	return t.Service.GetJob(ctx, accountID, bookID, jobID)
}

func (t *tracingService) CancelJob(ctx context.Context, accountID uint, bookID, jobID string) (result *JobResponse, err error) {
	ctx, span := t.start(ctx, "financerecognition.CancelJob", accountID, bookID, attribute.String("recognition.job_id", jobID))
	defer func() { finishRecognitionSpan(span, err) }()
	return t.Service.CancelJob(ctx, accountID, bookID, jobID)
}

func (t *tracingService) UpdateDraft(ctx context.Context, accountID uint, bookID, jobID, draftID string, patch DraftPatchRequest) (result *DraftResponse, err error) {
	ctx, span := t.start(ctx, "financerecognition.UpdateDraft", accountID, bookID, attribute.String("recognition.job_id", jobID), attribute.String("recognition.draft_id", draftID))
	defer func() { finishRecognitionSpan(span, err) }()
	return t.Service.UpdateDraft(ctx, accountID, bookID, jobID, draftID, patch)
}

func (t *tracingService) Confirm(ctx context.Context, accountID uint, bookID, jobID string, request ConfirmRequest) (result *ConfirmResponse, err error) {
	ctx, span := t.start(ctx, "financerecognition.Confirm", accountID, bookID, attribute.String("recognition.job_id", jobID), attribute.Int("recognition.draft_count", len(request.DraftIDs)))
	defer func() { finishRecognitionSpan(span, err) }()
	return t.Service.Confirm(ctx, accountID, bookID, jobID, request)
}

func (t *tracingService) start(ctx context.Context, name string, accountID uint, bookID string, attributes ...attribute.KeyValue) (context.Context, trace.Span) {
	attributes = append([]attribute.KeyValue{attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookID)}, attributes...)
	return t.tracer.Start(ctx, name, trace.WithAttributes(attributes...))
}

func finishRecognitionSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}
