package financeledger

import (
	"context"
	"time"

	"github.com/go-kit/log"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Service) Service {
	return func(next Service) Service {
		return &loggingService{Service: next, logger: log.With(logger, "service", "financeledger")}
	}
}

func (l *loggingService) ListAccounts(ctx context.Context, id uint, book string) (res []AccountResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListAccounts", "accountId", id, "bookId", book, "took", time.Since(begin), "err", err)
	}()
	return l.Service.ListAccounts(ctx, id, book)
}

func (l *loggingService) CreateAccount(ctx context.Context, id uint, book string, req AccountRequest) (res *AccountResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "CreateAccount", "accountId", id, "bookId", book, "took", time.Since(begin), "err", err)
	}()
	return l.Service.CreateAccount(ctx, id, book, req)
}

func (l *loggingService) UpdateAccount(ctx context.Context, id uint, book, accountID string, req AccountRuleRequest) (res *AccountResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "UpdateAccount", "accountId", id, "bookId", book, "accountPublicId", accountID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.UpdateAccount(ctx, id, book, accountID, req)
}

func (l *loggingService) PatchAccount(ctx context.Context, id uint, book, accountID string, req AccountPatchRequest) (res *AccountResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "PatchAccount", "accountId", id, "bookId", book, "accountPublicId", accountID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.PatchAccount(ctx, id, book, accountID, req)
}

func (l *loggingService) ListCategories(ctx context.Context, id uint, book string) (res []CategoryResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListCategories", "accountId", id, "bookId", book, "took", time.Since(begin), "err", err)
	}()
	return l.Service.ListCategories(ctx, id, book)
}

func (l *loggingService) CreateCategory(ctx context.Context, id uint, book string, req CategoryRequest) (res *CategoryResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "CreateCategory", "accountId", id, "bookId", book, "categoryKind", req.Kind, "took", time.Since(begin), "err", err)
	}()
	return l.Service.CreateCategory(ctx, id, book, req)
}

func (l *loggingService) ListTransactions(ctx context.Context, id uint, book, cursor, status, category string) (res *TransactionList, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListTransactions", "accountId", id, "bookId", book, "took", time.Since(begin), "err", err)
	}()
	return l.Service.ListTransactions(ctx, id, book, cursor, status, category)
}

func (l *loggingService) ListTrash(ctx context.Context, id uint, book string) (res []TransactionResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListTrash", "accountId", id, "bookId", book, "took", time.Since(begin), "err", err)
	}()
	return l.Service.ListTrash(ctx, id, book)
}

func (l *loggingService) GetTransaction(ctx context.Context, id uint, book, transactionID string) (res *TransactionResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "GetTransaction", "accountId", id, "bookId", book, "transactionPublicId", transactionID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.GetTransaction(ctx, id, book, transactionID)
}

func (l *loggingService) CreateTransaction(ctx context.Context, id uint, book, idempotencyKey, bodyHash string, req TransactionRequest) (res *TransactionResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "CreateTransaction", "accountId", id, "bookId", book, "took", time.Since(begin), "err", err)
	}()
	return l.Service.CreateTransaction(ctx, id, book, idempotencyKey, bodyHash, req)
}

func (l *loggingService) UpdateTransaction(ctx context.Context, id uint, book, transactionID string, req TransactionRequest) (res *TransactionResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "UpdateTransaction", "accountId", id, "bookId", book, "transactionPublicId", transactionID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.UpdateTransaction(ctx, id, book, transactionID, req)
}

func (l *loggingService) DeleteTransaction(ctx context.Context, id uint, book, transactionID string, version int64) (err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "DeleteTransaction", "accountId", id, "bookId", book, "transactionPublicId", transactionID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.DeleteTransaction(ctx, id, book, transactionID, version)
}

func (l *loggingService) RestoreTransaction(ctx context.Context, id uint, book, transactionID string, version int64) (res *TransactionResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "RestoreTransaction", "accountId", id, "bookId", book, "transactionPublicId", transactionID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.RestoreTransaction(ctx, id, book, transactionID, version)
}
