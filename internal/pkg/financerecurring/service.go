package financerecurring

import (
	"context"

	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
)

type service struct {
	repository recurringrepo.Repository
	writer     recurringrepo.LedgerWriter
}

// NewService creates the recurring business service. The optional writer is
// required only by confirm; list and rule CRUD do not need a ledger adapter.
func NewService(repository recurringrepo.Repository, writers ...recurringrepo.LedgerWriter) Service {
	var writer recurringrepo.LedgerWriter
	if len(writers) > 0 {
		writer = writers[0]
	}
	return &service{repository: repository, writer: writer}
}

func merchantInput(req MerchantRuleRequest, enabled bool) recurringrepo.MerchantRuleInput {
	priority := 0
	if req.Priority != nil {
		priority = *req.Priority
	}
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	return recurringrepo.MerchantRuleInput{Merchant: req.Merchant, CategoryID: req.CategoryID, Priority: priority, Enabled: enabled}
}

func recurringInput(req RecurringRuleRequest, current *recurringrepo.RecurringRule, enabled bool) recurringrepo.RecurringRuleInput {
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	input := recurringrepo.RecurringRuleInput{Kind: req.Kind, Frequency: req.Frequency, Interval: req.Interval, LocalTime: req.LocalTime, Weekday: req.Weekday, Monthday: req.Monthday, Merchant: req.Merchant, AmountFen: req.AmountFen, AccountID: req.AccountID, CategoryID: req.CategoryID, StartDate: req.StartDate, EndDate: req.EndDate, Enabled: enabled}
	if current != nil {
		if input.Kind == "" {
			input.Kind = current.Kind
		}
		if input.Frequency == "" {
			input.Frequency = current.Frequency
		}
		if input.Interval == 0 {
			input.Interval = current.Interval
		}
		if input.LocalTime == "" {
			input.LocalTime = current.LocalTime
		}
		if input.Weekday == nil {
			input.Weekday = current.Weekday
		}
		if input.Monthday == nil {
			input.Monthday = current.Monthday
		}
		if input.Merchant == "" {
			input.Merchant = current.Merchant
		}
		if input.AmountFen == 0 {
			input.AmountFen = current.AmountFen
		}
		if input.AccountID == "" {
			input.AccountID = current.AccountID
		}
		if input.CategoryID == "" {
			input.CategoryID = current.CategoryID
		}
		if input.StartDate == "" {
			input.StartDate = current.StartDate
		}
		if req.EndDate == nil {
			input.EndDate = current.EndDate
		}
	}
	return input
}

func (s *service) ListMerchantRules(ctx context.Context, accountID uint, bookID string) ([]recurringrepo.MerchantRule, error) {
	return s.repository.ListMerchantRules(ctx, accountID, bookID)
}
func (s *service) GetMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (*recurringrepo.MerchantRule, error) {
	return s.repository.GetMerchantRule(ctx, accountID, bookID, ruleID)
}
func (s *service) CreateMerchantRule(ctx context.Context, accountID uint, bookID string, req MerchantRuleRequest) (*recurringrepo.MerchantRule, error) {
	return s.repository.CreateMerchantRule(ctx, accountID, bookID, merchantInput(req, true))
}
func (s *service) UpdateMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string, req MerchantRuleRequest) (*recurringrepo.MerchantRule, error) {
	current, err := s.repository.GetMerchantRule(ctx, accountID, bookID, ruleID)
	if err != nil {
		return nil, err
	}
	if req.Merchant == "" {
		req.Merchant = current.Merchant
	}
	if req.CategoryID == "" {
		req.CategoryID = current.CategoryID
	}
	if req.Priority == nil {
		priority := current.Priority
		req.Priority = &priority
	}
	return s.repository.UpdateMerchantRule(ctx, accountID, bookID, ruleID, merchantInput(req, current.Enabled))
}
func (s *service) DeleteMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) error {
	return s.repository.DeleteMerchantRule(ctx, accountID, bookID, ruleID)
}
func (s *service) MatchCategory(ctx context.Context, accountID uint, bookID, merchant, categoryID string) (*recurringrepo.CategoryMatch, error) {
	if categoryID != "" {
		return nil, nil
	}
	return s.repository.MatchMerchantCategory(ctx, accountID, bookID, merchant)
}

func (s *service) ListRecurringRules(ctx context.Context, accountID uint, bookID string) ([]recurringrepo.RecurringRule, error) {
	return s.repository.ListRecurringRules(ctx, accountID, bookID)
}
func (s *service) GetRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (*recurringrepo.RecurringRule, error) {
	return s.repository.GetRecurringRule(ctx, accountID, bookID, ruleID)
}
func (s *service) CreateRecurringRule(ctx context.Context, accountID uint, bookID string, req RecurringRuleRequest) (*recurringrepo.RecurringRule, error) {
	return s.repository.CreateRecurringRule(ctx, accountID, bookID, recurringInput(req, nil, true))
}
func (s *service) UpdateRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string, req RecurringRuleRequest) (*recurringrepo.RecurringRule, error) {
	current, err := s.repository.GetRecurringRule(ctx, accountID, bookID, ruleID)
	if err != nil {
		return nil, err
	}
	return s.repository.UpdateRecurringRule(ctx, accountID, bookID, ruleID, recurringInput(req, current, current.Enabled))
}
func (s *service) DeleteRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) error {
	return s.repository.DeleteRecurringRule(ctx, accountID, bookID, ruleID)
}

func (s *service) ListOccurrences(ctx context.Context, accountID uint, bookID, status string) ([]recurringrepo.Occurrence, error) {
	return s.repository.ListOccurrences(ctx, accountID, bookID, recurringrepo.OccurrenceFilter{Status: status})
}
func (s *service) GetOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (*recurringrepo.Occurrence, error) {
	return s.repository.GetOccurrence(ctx, accountID, bookID, occurrenceID)
}
func (s *service) ConfirmOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (*recurringrepo.Occurrence, error) {
	return s.repository.ConfirmOccurrence(ctx, accountID, bookID, occurrenceID, s.writer)
}
func (s *service) SkipOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (*recurringrepo.Occurrence, error) {
	return s.repository.SkipOccurrence(ctx, accountID, bookID, occurrenceID)
}

var _ Service = (*service)(nil)
