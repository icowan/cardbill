package financeplanning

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

func NewTracing(t trace.Tracer) func(Service) Service {
	return func(n Service) Service { return &tracingService{Service: n, tracer: t} }
}
func (t *tracingService) GetBaseline(c context.Context, id uint, b string) (*BaselineResponse, error) {
	c, s := t.tracer.Start(c, "financeplanning.GetBaseline")
	defer s.End()
	return t.Service.GetBaseline(c, id, b)
}

func finishSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

func (t *tracingService) ListBudgets(c context.Context, id uint, b string) (v []BudgetResponse, err error) {
	c, span := t.tracer.Start(c, "financeplanning.ListBudgets", trace.WithAttributes(attribute.Int64("account.id", int64(id)), attribute.String("book.id", b)))
	defer func() { finishSpan(span, err) }()
	return t.Service.ListBudgets(c, id, b)
}

func (t *tracingService) SaveBudget(c context.Context, id uint, b string, request BudgetRequest) (v *BudgetResponse, err error) {
	c, span := t.tracer.Start(c, "financeplanning.SaveBudget", trace.WithAttributes(attribute.Int64("account.id", int64(id)), attribute.String("book.id", b), attribute.String("category.id", request.CategoryID), attribute.String("budget.period", request.Period)))
	defer func() { finishSpan(span, err) }()
	return t.Service.SaveBudget(c, id, b, request)
}

func (t *tracingService) ListGoals(c context.Context, id uint, b string) (v []GoalResponse, err error) {
	c, span := t.tracer.Start(c, "financeplanning.ListGoals", trace.WithAttributes(attribute.Int64("account.id", int64(id)), attribute.String("book.id", b)))
	defer func() { finishSpan(span, err) }()
	return t.Service.ListGoals(c, id, b)
}

func (t *tracingService) SaveGoal(c context.Context, id uint, b string, request GoalRequest) (v *GoalResponse, err error) {
	c, span := t.tracer.Start(c, "financeplanning.SaveGoal", trace.WithAttributes(attribute.Int64("account.id", int64(id)), attribute.String("book.id", b), attribute.String("goal.id", request.ID)))
	defer func() { finishSpan(span, err) }()
	return t.Service.SaveGoal(c, id, b, request)
}
