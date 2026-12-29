package financeexport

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

func (t *tracingService) Create(ctx context.Context, accountID uint, req CreateRequest) (*CreateResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.Create")
	defer span.End()
	return t.Service.Create(ctx, accountID, req)
}

func (t *tracingService) Get(ctx context.Context, accountID uint, exportID string) (*StatusResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.Get")
	defer span.End()
	return t.Service.Get(ctx, accountID, exportID)
}

func (t *tracingService) GenerateDownloadToken(ctx context.Context, accountID uint, exportID string) (*DownloadTokenResponse, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.GenerateDownloadToken")
	defer span.End()
	return t.Service.GenerateDownloadToken(ctx, accountID, exportID)
}

func (t *tracingService) Download(ctx context.Context, accountID uint, exportID, token string) (*DownloadArchive, error) {
	ctx, span := t.tracer.Start(ctx, "financeexport.Download")
	defer span.End()
	return t.Service.Download(ctx, accountID, exportID, token)
}
