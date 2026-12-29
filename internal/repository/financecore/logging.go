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

func (l *loggingRepository) UpdateAccountDetails(ctx context.Context, accountID uint, bookPublicID, publicID string, input AccountPatchInput) (res *AccountBalance, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "UpdateAccountDetails", "accountId", accountID, "bookId", bookPublicID, "accountPublicId", publicID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.UpdateAccountDetails(ctx, accountID, bookPublicID, publicID, input)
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

func (l *loggingRepository) UpdateBudget(ctx context.Context, accountID uint, bookPublicID, publicID string, input BudgetUpdateInput) (res *BudgetDTO, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "UpdateBudget", "accountId", accountID, "bookId", bookPublicID, "budgetPublicId", publicID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.UpdateBudget(ctx, accountID, bookPublicID, publicID, input)
}

func (l *loggingRepository) SaveGoal(ctx context.Context, accountID uint, bookPublicID string, input GoalInput) (res *model.FinanceSavingsGoal, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "SaveGoal", "accountId", accountID, "bookId", bookPublicID, "goalPublicId", input.ID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.SaveGoal(ctx, accountID, bookPublicID, input)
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

func (l *loggingRepository) RecordRecognitionRepayment(ctx context.Context, accountID uint, bookPublicID string, input RecognitionRepaymentInput) (res *TransactionDTO, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "RecordRecognitionRepayment", "accountId", accountID, "bookId", bookPublicID, "statementId", input.StatementPublicID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.RecordRecognitionRepayment(ctx, accountID, bookPublicID, input)
}

func (l *loggingRepository) ValidateRecognitionTransactions(ctx context.Context, accountID uint, bookPublicID string, inputs []RecognitionTransactionInput, requireExisting bool) (err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ValidateRecognitionTransactions", "accountId", accountID, "bookId", bookPublicID, "transactionCount", len(inputs), "requireExisting", requireExisting, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ValidateRecognitionTransactions(ctx, accountID, bookPublicID, inputs, requireExisting)
}

func (l *loggingRepository) ListTransactions(ctx context.Context, accountID uint, bookPublicID string, filter TransactionFilter) (res *TransactionPage, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListTransactions", "accountId", accountID, "bookId", bookPublicID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListTransactions(ctx, accountID, bookPublicID, filter)
}

func (l *loggingRepository) RecordRepayment(ctx context.Context, accountID uint, bookPublicID, statementPublicID string, input RepaymentInput) (res *RepaymentResult, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "RecordRepayment", "accountId", accountID, "bookId", bookPublicID, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.RecordRepayment(ctx, accountID, bookPublicID, statementPublicID, input)
}
