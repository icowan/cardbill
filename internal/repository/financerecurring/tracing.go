package financerecurring

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/trace"
)

type tracingRepository struct {
	Repository
	tracer trace.Tracer
}

// NewTracing adds OpenTelemetry spans to every recurring repository method.
func NewTracing(tracer trace.Tracer) func(Repository) Repository {
	return func(next Repository) Repository {
		return &tracingRepository{Repository: next, tracer: tracer}
	}
}

func (t *tracingRepository) start(ctx context.Context, name string) (context.Context, trace.Span, func(error)) {
	ctx, span := t.tracer.Start(ctx, "repository.financerecurring."+name)
	return ctx, span, func(err error) {
		if err != nil {
			span.RecordError(err)
		}
		span.End()
	}
}

func (t *tracingRepository) ListMerchantRules(ctx context.Context, accountID uint, bookID string) (result []MerchantRule, err error) {
	ctx, _, done := t.start(ctx, "ListMerchantRules")
	defer func() { done(err) }()
	return t.Repository.ListMerchantRules(ctx, accountID, bookID)
}
func (t *tracingRepository) GetMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *MerchantRule, err error) {
	ctx, _, done := t.start(ctx, "GetMerchantRule")
	defer func() { done(err) }()
	return t.Repository.GetMerchantRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingRepository) CreateMerchantRule(ctx context.Context, accountID uint, bookID string, input MerchantRuleInput) (result *MerchantRule, err error) {
	ctx, _, done := t.start(ctx, "CreateMerchantRule")
	defer func() { done(err) }()
	return t.Repository.CreateMerchantRule(ctx, accountID, bookID, input)
}
func (t *tracingRepository) UpdateMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string, input MerchantRuleInput) (result *MerchantRule, err error) {
	ctx, _, done := t.start(ctx, "UpdateMerchantRule")
	defer func() { done(err) }()
	return t.Repository.UpdateMerchantRule(ctx, accountID, bookID, ruleID, input)
}
func (t *tracingRepository) DeleteMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	ctx, _, done := t.start(ctx, "DeleteMerchantRule")
	defer func() { done(err) }()
	return t.Repository.DeleteMerchantRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingRepository) MatchMerchantCategory(ctx context.Context, accountID uint, bookID, merchant string) (result *CategoryMatch, err error) {
	ctx, _, done := t.start(ctx, "MatchMerchantCategory")
	defer func() { done(err) }()
	return t.Repository.MatchMerchantCategory(ctx, accountID, bookID, merchant)
}
func (t *tracingRepository) ListRecurringRules(ctx context.Context, accountID uint, bookID string) (result []RecurringRule, err error) {
	ctx, _, done := t.start(ctx, "ListRecurringRules")
	defer func() { done(err) }()
	return t.Repository.ListRecurringRules(ctx, accountID, bookID)
}
func (t *tracingRepository) GetRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *RecurringRule, err error) {
	ctx, _, done := t.start(ctx, "GetRecurringRule")
	defer func() { done(err) }()
	return t.Repository.GetRecurringRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingRepository) CreateRecurringRule(ctx context.Context, accountID uint, bookID string, input RecurringRuleInput) (result *RecurringRule, err error) {
	ctx, _, done := t.start(ctx, "CreateRecurringRule")
	defer func() { done(err) }()
	return t.Repository.CreateRecurringRule(ctx, accountID, bookID, input)
}
func (t *tracingRepository) UpdateRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string, input RecurringRuleInput) (result *RecurringRule, err error) {
	ctx, _, done := t.start(ctx, "UpdateRecurringRule")
	defer func() { done(err) }()
	return t.Repository.UpdateRecurringRule(ctx, accountID, bookID, ruleID, input)
}
func (t *tracingRepository) DeleteRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	ctx, _, done := t.start(ctx, "DeleteRecurringRule")
	defer func() { done(err) }()
	return t.Repository.DeleteRecurringRule(ctx, accountID, bookID, ruleID)
}
func (t *tracingRepository) LeaseDueRecurringRules(ctx context.Context, owner string, now, leaseUntil time.Time, limit int) (result []RecurringRule, err error) {
	ctx, _, done := t.start(ctx, "LeaseDueRecurringRules")
	defer func() { done(err) }()
	return t.Repository.LeaseDueRecurringRules(ctx, owner, now, leaseUntil, limit)
}
func (t *tracingRepository) GeneratePendingOccurrences(ctx context.Context, owner, ruleID string, now time.Time) (generated int, err error) {
	ctx, _, done := t.start(ctx, "GeneratePendingOccurrences")
	defer func() { done(err) }()
	return t.Repository.GeneratePendingOccurrences(ctx, owner, ruleID, now)
}
func (t *tracingRepository) ListOccurrences(ctx context.Context, accountID uint, bookID string, filter OccurrenceFilter) (result []Occurrence, err error) {
	ctx, _, done := t.start(ctx, "ListOccurrences")
	defer func() { done(err) }()
	return t.Repository.ListOccurrences(ctx, accountID, bookID, filter)
}
func (t *tracingRepository) GetOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *Occurrence, err error) {
	ctx, _, done := t.start(ctx, "GetOccurrence")
	defer func() { done(err) }()
	return t.Repository.GetOccurrence(ctx, accountID, bookID, occurrenceID)
}
func (t *tracingRepository) ConfirmOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string, writer LedgerWriter) (result *Occurrence, err error) {
	ctx, _, done := t.start(ctx, "ConfirmOccurrence")
	defer func() { done(err) }()
	return t.Repository.ConfirmOccurrence(ctx, accountID, bookID, occurrenceID, writer)
}
func (t *tracingRepository) SkipOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *Occurrence, err error) {
	ctx, _, done := t.start(ctx, "SkipOccurrence")
	defer func() { done(err) }()
	return t.Repository.SkipOccurrence(ctx, accountID, bookID, occurrenceID)
}
