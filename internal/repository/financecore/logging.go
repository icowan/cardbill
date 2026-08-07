package financecore

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/mingzhang/model"
)

type loggingRepository struct {
	Repository
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Repository) Repository {
	return func(next Repository) Repository {
		return &loggingRepository{Repository: next, logger: log.With(logger, "repository", "financecore")}
	}
}
func (l *loggingRepository) timed(method string, begin time.Time, err error) {
	_ = l.logger.Log("method", method, "took", time.Since(begin), "err", err)
}
func (l *loggingRepository) WithinTransaction(ctx context.Context, fn func(Repository) error) (err error) {
	begin := time.Now()
	defer func() { l.timed("WithinTransaction", begin, err) }()
	return l.Repository.WithinTransaction(ctx, fn)
}

func (l *loggingRepository) ListDeletedTransactions(ctx context.Context, accountID uint, bookPublicID string) (res []TransactionDTO, err error) {
	begin := time.Now()
	defer func() {
		l.timed("ListDeletedTransactions", begin, err)
	}()
	return l.Repository.ListDeletedTransactions(ctx, accountID, bookPublicID)
}

func (l *loggingRepository) ListCategories(ctx context.Context, accountID uint, bookPublicID string) (res []model.FinanceCategory, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListCategories", "accountId", accountID, "bookId", bookPublicID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListCategories(ctx, accountID, bookPublicID)
}

func (l *loggingRepository) CreateCategory(ctx context.Context, accountID uint, bookPublicID string, input CategoryInput) (res *model.FinanceCategory, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "CreateCategory", "accountId", accountID, "bookId", bookPublicID, "categoryKind", input.Kind, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.CreateCategory(ctx, accountID, bookPublicID, input)
}

func (l *loggingRepository) ListBudgets(ctx context.Context, accountID uint, bookPublicID string) (res []BudgetDTO, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListBudgets", "accountId", accountID, "bookId", bookPublicID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListBudgets(ctx, accountID, bookPublicID)
}

func (l *loggingRepository) SaveBudget(ctx context.Context, accountID uint, bookPublicID string, input BudgetInput) (res *BudgetDTO, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "SaveBudget", "accountId", accountID, "bookId", bookPublicID, "categoryId", input.CategoryID, "period", input.Period, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.SaveBudget(ctx, accountID, bookPublicID, input)
}

func (l *loggingRepository) CreateLiability(ctx context.Context, accountID uint, bookPublicID string, input LiabilityInput) (res *model.FinanceLiability, err error) {
	begin := time.Now()
	defer func() {
		l.timed("CreateLiability", begin, err)
	}()
	return l.Repository.CreateLiability(ctx, accountID, bookPublicID, input)
}

func (l *loggingRepository) UpdateLiability(ctx context.Context, accountID uint, bookPublicID, publicID string, input LiabilityPatchInput) (res *model.FinanceLiability, err error) {
	begin := time.Now()
	defer func() {
		l.timed("UpdateLiability", begin, err)
	}()
	return l.Repository.UpdateLiability(ctx, accountID, bookPublicID, publicID, input)
}

func (l *loggingRepository) DeleteLiability(ctx context.Context, accountID uint, bookPublicID, publicID string) (err error) {
	begin := time.Now()
	defer func() {
		l.timed("DeleteLiability", begin, err)
	}()
	return l.Repository.DeleteLiability(ctx, accountID, bookPublicID, publicID)
}
