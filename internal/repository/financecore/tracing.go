package financecore

import (
	"context"

	"github.com/icowan/cardbill/internal/mingzhang/model"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type tracingRepository struct {
	Repository
	tracer trace.Tracer
}

func NewTracing(tracer trace.Tracer) func(Repository) Repository {
	return func(next Repository) Repository { return &tracingRepository{Repository: next, tracer: tracer} }
}
func (t *tracingRepository) WithinTransaction(ctx context.Context, fn func(Repository) error) error {
	ctx, span := t.tracer.Start(ctx, "financecore.WithinTransaction")
	defer span.End()
	return t.Repository.WithinTransaction(ctx, fn)
}

func (t *tracingRepository) ListDeletedTransactions(ctx context.Context, accountID uint, bookPublicID string) ([]TransactionDTO, error) {
	ctx, span := t.tracer.Start(ctx, "financecore.ListDeletedTransactions")
	defer span.End()
	return t.Repository.ListDeletedTransactions(ctx, accountID, bookPublicID)
}

func finishRepositorySpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

func (t *tracingRepository) ListCategories(ctx context.Context, accountID uint, bookPublicID string) (res []model.FinanceCategory, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.ListCategories", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.ListCategories(ctx, accountID, bookPublicID)
}

func (t *tracingRepository) UpdateAccountDetails(ctx context.Context, accountID uint, bookPublicID, publicID string, input AccountPatchInput) (res *AccountBalance, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.UpdateAccountDetails", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID), attribute.String("finance_account.id", publicID)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.UpdateAccountDetails(ctx, accountID, bookPublicID, publicID, input)
}

func (t *tracingRepository) CreateCategory(ctx context.Context, accountID uint, bookPublicID string, input CategoryInput) (res *model.FinanceCategory, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.CreateCategory", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID), attribute.String("category.kind", input.Kind)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.CreateCategory(ctx, accountID, bookPublicID, input)
}

func (t *tracingRepository) ListBudgets(ctx context.Context, accountID uint, bookPublicID string) (res []BudgetDTO, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.ListBudgets", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.ListBudgets(ctx, accountID, bookPublicID)
}

func (t *tracingRepository) SaveBudget(ctx context.Context, accountID uint, bookPublicID string, input BudgetInput) (res *BudgetDTO, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.SaveBudget", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID), attribute.String("category.id", input.CategoryID), attribute.String("budget.period", input.Period)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.SaveBudget(ctx, accountID, bookPublicID, input)
}

func (t *tracingRepository) UpdateBudget(ctx context.Context, accountID uint, bookPublicID, publicID string, input BudgetUpdateInput) (res *BudgetDTO, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.UpdateBudget", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID), attribute.String("budget.id", publicID)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.UpdateBudget(ctx, accountID, bookPublicID, publicID, input)
}

func (t *tracingRepository) SaveGoal(ctx context.Context, accountID uint, bookPublicID string, input GoalInput) (res *model.FinanceSavingsGoal, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.SaveGoal", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID), attribute.String("goal.id", input.ID)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.SaveGoal(ctx, accountID, bookPublicID, input)
}

func (t *tracingRepository) CreateLiability(ctx context.Context, accountID uint, bookPublicID string, input LiabilityInput) (*model.FinanceLiability, error) {
	ctx, span := t.tracer.Start(ctx, "financecore.CreateLiability")
	defer span.End()
	return t.Repository.CreateLiability(ctx, accountID, bookPublicID, input)
}

func (t *tracingRepository) UpdateLiability(ctx context.Context, accountID uint, bookPublicID, publicID string, input LiabilityPatchInput) (*model.FinanceLiability, error) {
	ctx, span := t.tracer.Start(ctx, "financecore.UpdateLiability")
	defer span.End()
	return t.Repository.UpdateLiability(ctx, accountID, bookPublicID, publicID, input)
}

func (t *tracingRepository) DeleteLiability(ctx context.Context, accountID uint, bookPublicID, publicID string) error {
	ctx, span := t.tracer.Start(ctx, "financecore.DeleteLiability")
	defer span.End()
	return t.Repository.DeleteLiability(ctx, accountID, bookPublicID, publicID)
}

func (t *tracingRepository) RecordRecognitionRepayment(ctx context.Context, accountID uint, bookPublicID string, input RecognitionRepaymentInput) (res *TransactionDTO, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.RecordRecognitionRepayment", trace.WithAttributes(
		attribute.Int64("account.id", int64(accountID)),
		attribute.String("book.id", bookPublicID),
		attribute.String("statement.id", input.StatementPublicID),
	))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.RecordRecognitionRepayment(ctx, accountID, bookPublicID, input)
}

func (t *tracingRepository) ValidateRecognitionTransactions(ctx context.Context, accountID uint, bookPublicID string, inputs []RecognitionTransactionInput, requireExisting bool) (err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.ValidateRecognitionTransactions", trace.WithAttributes(
		attribute.Int64("account.id", int64(accountID)),
		attribute.String("book.id", bookPublicID),
		attribute.Int("transaction.count", len(inputs)),
		attribute.Bool("transaction.require_existing", requireExisting),
	))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.ValidateRecognitionTransactions(ctx, accountID, bookPublicID, inputs, requireExisting)
}

func (t *tracingRepository) ListTransactions(ctx context.Context, accountID uint, bookPublicID string, filter TransactionFilter) (res *TransactionPage, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.ListTransactions", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.ListTransactions(ctx, accountID, bookPublicID, filter)
}

func (t *tracingRepository) RecordRepayment(ctx context.Context, accountID uint, bookPublicID, statementPublicID string, input RepaymentInput) (res *RepaymentResult, err error) {
	ctx, span := t.tracer.Start(ctx, "financecore.RecordRepayment", trace.WithAttributes(attribute.Int64("account.id", int64(accountID)), attribute.String("book.id", bookPublicID)))
	defer func() { finishRepositorySpan(span, err) }()
	return t.Repository.RecordRepayment(ctx, accountID, bookPublicID, statementPublicID, input)
}
