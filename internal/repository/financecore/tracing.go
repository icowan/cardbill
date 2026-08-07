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
