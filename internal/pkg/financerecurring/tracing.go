package financerecurring

import (
	"context"

	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
	"go.opentelemetry.io/otel/trace"
)

type tracingService struct {
	Service
	tracer trace.Tracer
}

// NewTracing adds OpenTelemetry spans to every recurring service method.
func NewTracing(tracer trace.Tracer) func(Service) Service {
	return func(next Service) Service { return &tracingService{Service: next, tracer: tracer} }
}

func (t *tracingService) finish(ctx context.Context, name string, err *error) (context.Context, func()) {
	ctx, span := t.tracer.Start(ctx, "financerecurring."+name)
	return ctx, func() {
		if err != nil && *err != nil {
			span.RecordError(*err)
		}
		span.End()
	}
}
func (t *tracingService) ListMerchantRules(ctx context.Context, accountID uint, bookID string) (result []recurringrepo.MerchantRule, err error) {
	ctx, done := t.finish(ctx, "ListMerchantRules", &err)
	defer func() { done() }()
	return t.Service.ListMerchantRules(ctx, accountID, bookID)
}
func (t *tracingService) GetMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *recurringrepo.MerchantRule, err error) {
	ctx, done := t.finish(ctx, "GetMerchantRule", &err)
	defer func() { done() }()
	return t.Service.GetMerchantRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingService) CreateMerchantRule(ctx context.Context, accountID uint, bookID string, req MerchantRuleRequest) (result *recurringrepo.MerchantRule, err error) {
	ctx, done := t.finish(ctx, "CreateMerchantRule", &err)
	defer func() { done() }()
	return t.Service.CreateMerchantRule(ctx, accountID, bookID, req)
}
func (t *tracingService) UpdateMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string, req MerchantRuleRequest) (result *recurringrepo.MerchantRule, err error) {
	ctx, done := t.finish(ctx, "UpdateMerchantRule", &err)
	defer func() { done() }()
	return t.Service.UpdateMerchantRule(ctx, accountID, bookID, ruleID, req)
}
func (t *tracingService) DeleteMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	ctx, done := t.finish(ctx, "DeleteMerchantRule", &err)
	defer func() { done() }()
	return t.Service.DeleteMerchantRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingService) MatchCategory(ctx context.Context, accountID uint, bookID, merchant, categoryID string) (result *recurringrepo.CategoryMatch, err error) {
	ctx, done := t.finish(ctx, "MatchCategory", &err)
	defer func() { done() }()
	return t.Service.MatchCategory(ctx, accountID, bookID, merchant, categoryID)
}
func (t *tracingService) ListRecurringRules(ctx context.Context, accountID uint, bookID string) (result []recurringrepo.RecurringRule, err error) {
	ctx, done := t.finish(ctx, "ListRecurringRules", &err)
	defer func() { done() }()
	return t.Service.ListRecurringRules(ctx, accountID, bookID)
}
func (t *tracingService) GetRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *recurringrepo.RecurringRule, err error) {
	ctx, done := t.finish(ctx, "GetRecurringRule", &err)
	defer func() { done() }()
	return t.Service.GetRecurringRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingService) CreateRecurringRule(ctx context.Context, accountID uint, bookID string, req RecurringRuleRequest) (result *recurringrepo.RecurringRule, err error) {
	ctx, done := t.finish(ctx, "CreateRecurringRule", &err)
	defer func() { done() }()
	return t.Service.CreateRecurringRule(ctx, accountID, bookID, req)
}
func (t *tracingService) UpdateRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string, req RecurringRuleRequest) (result *recurringrepo.RecurringRule, err error) {
	ctx, done := t.finish(ctx, "UpdateRecurringRule", &err)
	defer func() { done() }()
	return t.Service.UpdateRecurringRule(ctx, accountID, bookID, ruleID, req)
}
func (t *tracingService) DeleteRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	ctx, done := t.finish(ctx, "DeleteRecurringRule", &err)
	defer func() { done() }()
	return t.Service.DeleteRecurringRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingService) ListOccurrences(ctx context.Context, accountID uint, bookID, status string) (result []recurringrepo.Occurrence, err error) {
	ctx, done := t.finish(ctx, "ListOccurrences", &err)
	defer func() { done() }()
	return t.Service.ListOccurrences(ctx, accountID, bookID, status)
}
func (t *tracingService) GetOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *recurringrepo.Occurrence, err error) {
	ctx, done := t.finish(ctx, "GetOccurrence", &err)
	defer func() { done() }()
	return t.Service.GetOccurrence(ctx, accountID, bookID, occurrenceID)
}
func (t *tracingService) ConfirmOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *recurringrepo.Occurrence, err error) {
	ctx, done := t.finish(ctx, "ConfirmOccurrence", &err)
	defer func() { done() }()
	return t.Service.ConfirmOccurrence(ctx, accountID, bookID, occurrenceID)
}
func (t *tracingService) SkipOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *recurringrepo.Occurrence, err error) {
	ctx, done := t.finish(ctx, "SkipOccurrence", &err)
	defer func() { done() }()
	return t.Service.SkipOccurrence(ctx, accountID, bookID, occurrenceID)
}
