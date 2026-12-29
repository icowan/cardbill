package financerecurring

import (
	"context"

	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
)

type MerchantRuleRequest struct {
	Merchant   string `json:"merchant"`
	CategoryID string `json:"categoryId"`
	Priority   *int   `json:"priority"`
	Enabled    *bool  `json:"enabled"`
}

type RecurringRuleRequest struct {
	Kind       string  `json:"kind"`
	Frequency  string  `json:"frequency"`
	Interval   int     `json:"interval"`
	LocalTime  string  `json:"localTime"`
	Weekday    *int    `json:"weekday"`
	Monthday   *int    `json:"monthday"`
	Merchant   string  `json:"merchant"`
	AmountFen  int64   `json:"amountFen"`
	AccountID  string  `json:"accountId"`
	CategoryID string  `json:"categoryId"`
	StartDate  string  `json:"startDate"`
	EndDate    *string `json:"endDate"`
	Enabled    *bool   `json:"enabled"`
}

type Service interface {
	ListMerchantRules(ctx context.Context, accountID uint, bookID string) ([]recurringrepo.MerchantRule, error)
	GetMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) (*recurringrepo.MerchantRule, error)
	CreateMerchantRule(ctx context.Context, accountID uint, bookID string, req MerchantRuleRequest) (*recurringrepo.MerchantRule, error)
	UpdateMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string, req MerchantRuleRequest) (*recurringrepo.MerchantRule, error)
	DeleteMerchantRule(ctx context.Context, accountID uint, bookID, ruleID string) error
	MatchCategory(ctx context.Context, accountID uint, bookID, merchant, categoryID string) (*recurringrepo.CategoryMatch, error)

	ListRecurringRules(ctx context.Context, accountID uint, bookID string) ([]recurringrepo.RecurringRule, error)
	GetRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) (*recurringrepo.RecurringRule, error)
	CreateRecurringRule(ctx context.Context, accountID uint, bookID string, req RecurringRuleRequest) (*recurringrepo.RecurringRule, error)
	UpdateRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string, req RecurringRuleRequest) (*recurringrepo.RecurringRule, error)
	DeleteRecurringRule(ctx context.Context, accountID uint, bookID, ruleID string) error

	ListOccurrences(ctx context.Context, accountID uint, bookID, status string) ([]recurringrepo.Occurrence, error)
	GetOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (*recurringrepo.Occurrence, error)
	ConfirmOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (*recurringrepo.Occurrence, error)
	SkipOccurrence(ctx context.Context, accountID uint, bookID, occurrenceID string) (*recurringrepo.Occurrence, error)
}
