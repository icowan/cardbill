package financeledger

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

func finishSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
	}
	span.End()
}

func (t *tracingService) ListAccounts(ctx context.Context, id uint, book string) (res []AccountResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.ListAccounts")
	defer func() { finishSpan(span, err) }()
	return t.Service.ListAccounts(ctx, id, book)
}

func (t *tracingService) CreateAccount(ctx context.Context, id uint, book string, req AccountRequest) (res *AccountResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.CreateAccount")
	defer func() { finishSpan(span, err) }()
	return t.Service.CreateAccount(ctx, id, book, req)
}

func (t *tracingService) UpdateAccount(ctx context.Context, id uint, book, accountID string, req AccountRuleRequest) (res *AccountResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.UpdateAccount")
	defer func() { finishSpan(span, err) }()
	return t.Service.UpdateAccount(ctx, id, book, accountID, req)
}

func (t *tracingService) PatchAccount(ctx context.Context, id uint, book, accountID string, req AccountPatchRequest) (res *AccountResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.PatchAccount")
	defer func() { finishSpan(span, err) }()
	return t.Service.PatchAccount(ctx, id, book, accountID, req)
}

func (t *tracingService) ListCategories(ctx context.Context, id uint, book string) (res []CategoryResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.ListCategories")
	defer func() { finishSpan(span, err) }()
	return t.Service.ListCategories(ctx, id, book)
}

func (t *tracingService) CreateCategory(ctx context.Context, id uint, book string, req CategoryRequest) (res *CategoryResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.CreateCategory")
	defer func() { finishSpan(span, err) }()
	return t.Service.CreateCategory(ctx, id, book, req)
}

func (t *tracingService) ListTransactions(ctx context.Context, id uint, book, cursor, status, category string) (res *TransactionList, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.ListTransactions")
	defer func() { finishSpan(span, err) }()
	return t.Service.ListTransactions(ctx, id, book, cursor, status, category)
}

func (t *tracingService) ListTrash(ctx context.Context, id uint, book string) (res []TransactionResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.ListTrash")
	defer func() { finishSpan(span, err) }()
	return t.Service.ListTrash(ctx, id, book)
}

func (t *tracingService) GetTransaction(ctx context.Context, id uint, book, transactionID string) (res *TransactionResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.GetTransaction")
	defer func() { finishSpan(span, err) }()
	return t.Service.GetTransaction(ctx, id, book, transactionID)
}

func (t *tracingService) CreateTransaction(ctx context.Context, id uint, book, idempotencyKey, bodyHash string, req TransactionRequest) (res *TransactionResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.CreateTransaction")
	defer func() { finishSpan(span, err) }()
	return t.Service.CreateTransaction(ctx, id, book, idempotencyKey, bodyHash, req)
}

func (t *tracingService) UpdateTransaction(ctx context.Context, id uint, book, transactionID string, req TransactionRequest) (res *TransactionResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.UpdateTransaction")
	defer func() { finishSpan(span, err) }()
	return t.Service.UpdateTransaction(ctx, id, book, transactionID, req)
}

func (t *tracingService) DeleteTransaction(ctx context.Context, id uint, book, transactionID string, version int64) (err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.DeleteTransaction")
	defer func() { finishSpan(span, err) }()
	return t.Service.DeleteTransaction(ctx, id, book, transactionID, version)
}

func (t *tracingService) RestoreTransaction(ctx context.Context, id uint, book, transactionID string, version int64) (res *TransactionResponse, err error) {
	ctx, span := t.tracer.Start(ctx, "financeledger.RestoreTransaction")
	defer func() { finishSpan(span, err) }()
	return t.Service.RestoreTransaction(ctx, id, book, transactionID, version)
}
