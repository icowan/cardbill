package financerecurring

import (
	"context"
	"time"

	"github.com/go-kit/log"
	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
)

type loggingService struct {
	Service
	logger log.Logger
}

// NewLogging adds structured timing logs to every recurring service method.
func NewLogging(logger log.Logger) func(Service) Service {
	return func(next Service) Service {
		return &loggingService{Service: next, logger: log.With(logger, "service", "financerecurring")}
	}
}

func (l *loggingService) timed(method string, accountID uint, bookID string, begin time.Time, err error) {
	_ = l.logger.Log("method", method, "accountId", accountID, "bookId", bookID, "took", time.Since(begin), "err", err)
}
func (l *loggingService) ListMerchantRules(ctx context.Context, accountID uint, bookID string) (result []recurringrepo.MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.timed("ListMerchantRules", accountID, bookID, begin, err) }()
	return l.Service.ListMerchantRules(ctx, accountID, bookID)
}
func (l *loggingService) GetMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *recurringrepo.MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.timed("GetMerchantRule", accountID, bookID, begin, err) }()
	return l.Service.GetMerchantRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingService) CreateMerchantRule(ctx context.Context, accountID uint, bookID string, req MerchantRuleRequest) (result *recurringrepo.MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.timed("CreateMerchantRule", accountID, bookID, begin, err) }()
	return l.Service.CreateMerchantRule(ctx, accountID, bookID, req)
}
func (l *loggingService) UpdateMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string, req MerchantRuleRequest) (result *recurringrepo.MerchantRule, err error) {
	begin := time.Now()
	defer func() { l.timed("UpdateMerchantRule", accountID, bookID, begin, err) }()
	return l.Service.UpdateMerchantRule(ctx, accountID, bookID, ruleID, req)
}
func (l *loggingService) DeleteMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	begin := time.Now()
	defer func() { l.timed("DeleteMerchantRule", accountID, bookID, begin, err) }()
	return l.Service.DeleteMerchantRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingService) MatchCategory(ctx context.Context, accountID uint, bookID, merchant, categoryID string) (result *recurringrepo.CategoryMatch, err error) {
	begin := time.Now()
	defer func() { l.timed("MatchCategory", accountID, bookID, begin, err) }()
	return l.Service.MatchCategory(ctx, accountID, bookID, merchant, categoryID)
}
func (l *loggingService) ListRecurringRules(ctx context.Context, accountID uint, bookID string) (result []recurringrepo.RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.timed("ListRecurringRules", accountID, bookID, begin, err) }()
	return l.Service.ListRecurringRules(ctx, accountID, bookID)
}
func (l *loggingService) GetRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (result *recurringrepo.RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.timed("GetRecurringRule", accountID, bookID, begin, err) }()
	return l.Service.GetRecurringRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingService) CreateRecurringRule(ctx context.Context, accountID uint, bookID string, req RecurringRuleRequest) (result *recurringrepo.RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.timed("CreateRecurringRule", accountID, bookID, begin, err) }()
	return l.Service.CreateRecurringRule(ctx, accountID, bookID, req)
}
func (l *loggingService) UpdateRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string, req RecurringRuleRequest) (result *recurringrepo.RecurringRule, err error) {
	begin := time.Now()
	defer func() { l.timed("UpdateRecurringRule", accountID, bookID, begin, err) }()
	return l.Service.UpdateRecurringRule(ctx, accountID, bookID, ruleID, req)
}
func (l *loggingService) DeleteRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (err error) {
	begin := time.Now()
	defer func() { l.timed("DeleteRecurringRule", accountID, bookID, begin, err) }()
	return l.Service.DeleteRecurringRule(ctx, accountID, bookID, ruleID)
}
func (l *loggingService) ListOccurrences(ctx context.Context, accountID uint, bookID, status string) (result []recurringrepo.Occurrence, err error) {
	begin := time.Now()
	defer func() { l.timed("ListOccurrences", accountID, bookID, begin, err) }()
	return l.Service.ListOccurrences(ctx, accountID, bookID, status)
}
func (l *loggingService) GetOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *recurringrepo.Occurrence, err error) {
	begin := time.Now()
	defer func() { l.timed("GetOccurrence", accountID, bookID, begin, err) }()
	return l.Service.GetOccurrence(ctx, accountID, bookID, occurrenceID)
}
func (l *loggingService) ConfirmOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *recurringrepo.Occurrence, err error) {
	begin := time.Now()
	defer func() { l.timed("ConfirmOccurrence", accountID, bookID, begin, err) }()
	return l.Service.ConfirmOccurrence(ctx, accountID, bookID, occurrenceID)
}
func (l *loggingService) SkipOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (result *recurringrepo.Occurrence, err error) {
	begin := time.Now()
	defer func() { l.timed("SkipOccurrence", accountID, bookID, begin, err) }()
	return l.Service.SkipOccurrence(ctx, accountID, bookID, occurrenceID)
}
