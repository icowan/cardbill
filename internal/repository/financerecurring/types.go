package financerecurring

import (
	"context"
	"time"
)

const (
	// OccurrenceStatusPending is an occurrence waiting for a user decision.
	OccurrenceStatusPending = "pending"
	// OccurrenceStatusConfirming reserves an occurrence while the ledger is called.
	OccurrenceStatusConfirming = "confirming"
	// OccurrenceStatusConfirmed is an occurrence linked to a ledger transaction.
	OccurrenceStatusConfirmed = "confirmed"
	// OccurrenceStatusSkipped is an occurrence intentionally omitted by a user.
	OccurrenceStatusSkipped = "skipped"
)

// MerchantRule is the public representation of a merchant classification rule.
type MerchantRule struct {
	ID         string    `json:"id"`
	BookID     string    `json:"bookId"`
	Merchant   string    `json:"merchant"`
	CategoryID string    `json:"categoryId"`
	Priority   int       `json:"priority"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// MerchantRuleInput contains the normalized-rule-independent write fields.
type MerchantRuleInput struct {
	Merchant   string
	CategoryID string
	Priority   int
	Enabled    bool
}

// CategoryMatch is the category selected by a merchant rule.
type CategoryMatch struct {
	RuleID     string `json:"ruleId"`
	CategoryID string `json:"categoryId"`
}

// RecurringRule is the public representation of a recurring transaction rule.
type RecurringRule struct {
	InternalID       uint       `json:"-"`
	ID               string     `json:"id"`
	BookID           string     `json:"bookId"`
	Kind             string     `json:"kind"`
	Frequency        string     `json:"frequency"`
	Interval         int        `json:"interval"`
	LocalTime        string     `json:"localTime"`
	Weekday          *int       `json:"weekday,omitempty"`
	Monthday         *int       `json:"monthday,omitempty"`
	Timezone         string     `json:"timezone"`
	Merchant         string     `json:"merchant"`
	AmountFen        int64      `json:"amountFen"`
	AccountID        string     `json:"accountId"`
	CategoryID       string     `json:"categoryId"`
	StartDate        string     `json:"startDate"`
	EndDate          *string    `json:"endDate,omitempty"`
	Enabled          bool       `json:"enabled"`
	NextOccurrenceAt *time.Time `json:"nextOccurrenceAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

// RecurringRuleInput contains the complete recurring-rule write fields.
type RecurringRuleInput struct {
	Kind       string
	Frequency  string
	Interval   int
	LocalTime  string
	Weekday    *int
	Monthday   *int
	Merchant   string
	AmountFen  int64
	AccountID  string
	CategoryID string
	StartDate  string
	EndDate    *string
	Enabled    bool
}

// RecurringSchedule is the timezone-aware schedule used by the worker.
type RecurringSchedule struct {
	Frequency string
	Interval  int
	LocalTime string
	Weekday   *int
	Monthday  *int
	Timezone  string
	StartDate string
	EndDate   *string
}

// Occurrence is a generated instance that remains pending or confirming until resolved.
type Occurrence struct {
	ID                  string     `json:"id"`
	BookID              string     `json:"bookId"`
	RuleID              string     `json:"ruleId"`
	Kind                string     `json:"kind"`
	Merchant            string     `json:"merchant"`
	AmountFen           int64      `json:"amountFen"`
	AccountID           string     `json:"accountId"`
	CategoryID          string     `json:"categoryId"`
	ScheduledAt         time.Time  `json:"scheduledAt"`
	IdempotencyKey      string     `json:"idempotencyKey"`
	Status              string     `json:"status"`
	Version             int64      `json:"version"`
	TransactionPublicID *string    `json:"transactionId,omitempty"`
	ConfirmedBy         *uint      `json:"-"`
	ConfirmedAt         *time.Time `json:"confirmedAt,omitempty"`
	SkippedAt           *time.Time `json:"skippedAt,omitempty"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
}

// OccurrenceFilter limits occurrence listing to one status when provided.
type OccurrenceFilter struct {
	Status string
}

// LedgerWriteRequest is the stable adapter contract for the existing ledger.
type LedgerWriteRequest struct {
	BookID         string
	RuleID         string
	OccurrenceID   string
	IdempotencyKey string
	Kind           string
	Merchant       string
	AmountFen      int64
	AccountID      string
	CategoryID     string
	OccurredAt     time.Time
}

// LedgerWriteResult contains the existing ledger transaction public ID.
type LedgerWriteResult struct {
	TransactionPublicID string
}

// LedgerWriter writes a confirmed occurrence to the existing ledger.
// The repository invokes it outside the occurrence transaction and always
// supplies the confirming account and same idempotency key for retries.
type LedgerWriter interface {
	Write(ctx context.Context, accountID uint, request LedgerWriteRequest) (LedgerWriteResult, error)
}

// ErrLeaseLost signals that another worker owns or has taken over a rule lease.
var ErrLeaseLost = leaseLostError{}

type leaseLostError struct{}

func (leaseLostError) Error() string { return "recurring rule lease lost" }

// Repository stores classification rules, recurring rules, and occurrences.
type Repository interface {
	ListMerchantRules(ctx context.Context, accountID uint, bookPublicID string) ([]MerchantRule, error)
	GetMerchantRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) (*MerchantRule, error)
	CreateMerchantRule(ctx context.Context, accountID uint, bookPublicID string, input MerchantRuleInput) (*MerchantRule, error)
	UpdateMerchantRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string, input MerchantRuleInput) (*MerchantRule, error)
	DeleteMerchantRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) error
	MatchMerchantCategory(ctx context.Context, accountID uint, bookPublicID, merchant string) (*CategoryMatch, error)

	ListRecurringRules(ctx context.Context, accountID uint, bookPublicID string) ([]RecurringRule, error)
	GetRecurringRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) (*RecurringRule, error)
	CreateRecurringRule(ctx context.Context, accountID uint, bookPublicID string, input RecurringRuleInput) (*RecurringRule, error)
	UpdateRecurringRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string, input RecurringRuleInput) (*RecurringRule, error)
	DeleteRecurringRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) error

	LeaseDueRecurringRules(ctx context.Context, owner string, now, leaseUntil time.Time, limit int) ([]RecurringRule, error)
	GeneratePendingOccurrences(ctx context.Context, owner, rulePublicID string, now time.Time) (int, error)
	ListOccurrences(ctx context.Context, accountID uint, bookPublicID string, filter OccurrenceFilter) ([]Occurrence, error)
	GetOccurrence(ctx context.Context, accountID uint, bookPublicID, occurrencePublicID string) (*Occurrence, error)
	ConfirmOccurrence(ctx context.Context, accountID uint, bookPublicID, occurrencePublicID string, writer LedgerWriter) (*Occurrence, error)
	SkipOccurrence(ctx context.Context, accountID uint, bookPublicID, occurrencePublicID string) (*Occurrence, error)
}
