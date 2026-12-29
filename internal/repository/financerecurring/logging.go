package financerecurring

import (
	"context"
	"time"

	"github.com/go-kit/log"
)

type loggingRepository struct {
	Repository
	logger log.Logger
}

// NewLogging adds structured timing logs to every recurring repository method.
func NewLogging(logger log.Logger) func(Repository) Repository {
	return func(next Repository) Repository {
		return &loggingRepository{Repository: next, logger: log.With(logger, "repository", "financerecurring")}
	}
}

func (l *loggingRepository) log(method string, accountID uint, bookID string, begin time.Time, err error) {
	_ = l.logger.Log("method", method, "accountId", accountID, "bookId", bookID, "took", time.Since(begin), "err", err)
}

func (l *loggingRepository) ListMerchantRules(ctx context.Context, accountID uint, bookID string) (result []MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.log("ListMerchantRules", accountID, bookID, begin, err) }()
	return l.Repository.ListMerchantRules(ctx, accountID, bookID)
}
func (l *loggingRepository) GetMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.log("GetMerchantRule", accountID, bookID, begin, err) }()
	return l.Repository.GetMerchantRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingRepository) CreateMerchantRule(ctx context.Context, accountID uint, bookID string, input MerchantRuleInput) (result *MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.log("CreateMerchantRule", accountID, bookID, begin, err) }()
	return l.Repository.CreateMerchantRule(ctx, accountID, bookID, input)
}
func (l *loggingRepository) UpdateMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string, input MerchantRuleInput) (result *MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.log("UpdateMerchantRule", accountID, bookID, begin, err) }()
	return l.Repository.UpdateMerchantRule(ctx, accountID, bookID, ruleID, input)
}
func (l *loggingRepository) DeleteMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	begin := time.Now()
	defer func() { l.log("DeleteMerchantRule", accountID, bookID, begin, err) }()
	return l.Repository.DeleteMerchantRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingRepository) MatchMerchantCategory(ctx context.Context, accountID uint, bookID, merchant string) (result *CategoryMatch, err error) {
	begin := time.Now()
	defer func() { l.log("MatchMerchantCategory", accountID, bookID, begin, err) }()
	return l.Repository.MatchMerchantCategory(ctx, accountID, bookID, merchant)
}
func (l *loggingRepository) ListRecurringRules(ctx context.Context, accountID uint, bookID string) (result []RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.log("ListRecurringRules", accountID, bookID, begin, err) }()
	return l.Repository.ListRecurringRules(ctx, accountID, bookID)
}
func (l *loggingRepository) GetRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.log("GetRecurringRule", accountID, bookID, begin, err) }()
	return l.Repository.GetRecurringRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingRepository) CreateRecurringRule(ctx context.Context, accountID uint, bookID string, input RecurringRuleInput) (result *RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.log("CreateRecurringRule", accountID, bookID, begin, err) }()
	return l.Repository.CreateRecurringRule(ctx, accountID, bookID, input)
}
func (l *loggingRepository) UpdateRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string, input RecurringRuleInput) (result *RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.log("UpdateRecurringRule", accountID, bookID, begin, err) }()
	return l.Repository.UpdateRecurringRule(ctx, accountID, bookID, ruleID, input)
}
func (l *loggingRepository) DeleteRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	begin := time.Now()
	defer func() { l.log("DeleteRecurringRule", accountID, bookID, begin, err) }()
	return l.Repository.DeleteRecurringRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingRepository) LeaseDueRecurringRules(ctx context.Context, owner string, now, leaseUntil time.Time, limit int) (result []RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.log("LeaseDueRecurringRules", 0, "", begin, err) }()
	return l.Repository.LeaseDueRecurringRules(ctx, owner, now, leaseUntil, limit)
}
func (l *loggingRepository) GeneratePendingOccurrences(ctx context.Context, owner, ruleID string, now time.Time) (generated int, err error) {
	begin := time.Now()
	defer func() { l.log("GeneratePendingOccurrences", 0, "", begin, err) }()
	return l.Repository.GeneratePendingOccurrences(ctx, owner, ruleID, now)
}
func (l *loggingRepository) ListOccurrences(ctx context.Context, accountID uint, bookID string, filter OccurrenceFilter) (result []Occurrence, err error) {
	begin := time.Now()
	defer func() { l.log("ListOccurrences", accountID, bookID, begin, err) }()
	return l.Repository.ListOccurrences(ctx, accountID, bookID, filter)
}
func (l *loggingRepository) GetOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *Occurrence, err error) {
	begin := time.Now()
	defer func() { l.log("GetOccurrence", accountID, bookID, begin, err) }()
	return l.Repository.GetOccurrence(ctx, accountID, bookID, occurrenceID)
}
func (l *loggingRepository) ConfirmOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string, writer LedgerWriter) (result *Occurrence, err error) {
	begin := time.Now()
	defer func() { l.log("ConfirmOccurrence", accountID, bookID, begin, err) }()
	return l.Repository.ConfirmOccurrence(ctx, accountID, bookID, occurrenceID, writer)
}
func (l *loggingRepository) SkipOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *Occurrence, err error) {
	begin := time.Now()
	defer func() { l.log("SkipOccurrence", accountID, bookID, begin, err) }()
	return l.Repository.SkipOccurrence(ctx, accountID, bookID, occurrenceID)
}
