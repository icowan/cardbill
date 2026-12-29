package financeexport

import "time"

const (
	ScopeProfile = "profile"
	ScopeBook    = "book"

	StatusPreparing = "preparing"
	StatusReady     = "ready"
	StatusFailed    = "failed"
	StatusExpired   = "expired"
)

type CreateInput struct {
	Scope  string
	BookID string
}

// PreparingCursor identifies the last row returned by a recovery page.
type PreparingCursor struct {
	CreatedAt time.Time
	ID        uint
}

type PrivacyPreferenceData struct {
	OriginalImageRetention string `json:"originalImageRetention"`
	AnalyticsConsent       bool   `json:"analyticsConsent"`
}

type ProfileData struct {
	ID                    string                `json:"id"`
	DisplayName           string                `json:"displayName"`
	Status                string                `json:"status"`
	PrivacyPolicyVersion  string                `json:"privacyPolicyVersion"`
	PrivacyConsentedAt    string                `json:"privacyConsentedAt,omitempty"`
	PrimaryGoal           string                `json:"primaryGoal,omitempty"`
	OnboardingCompletedAt string                `json:"onboardingCompletedAt,omitempty"`
	OnboardingPath        string                `json:"onboardingPath,omitempty"`
	Preferences           PrivacyPreferenceData `json:"preferences"`
}

type BookData struct {
	ID                   string                    `json:"id"`
	Name                 string                    `json:"name"`
	Kind                 string                    `json:"kind"`
	Timezone             string                    `json:"timezone"`
	Currency             string                    `json:"currency"`
	Version              int64                     `json:"version"`
	Accounts             []AccountData             `json:"accounts"`
	Categories           []CategoryData            `json:"categories"`
	MerchantRules        []MerchantRuleData        `json:"merchantRules"`
	Transactions         []TransactionData         `json:"transactions"`
	Budgets              []BudgetData              `json:"budgets"`
	Goals                []GoalData                `json:"goals"`
	Statements           []StatementData           `json:"statements"`
	Liabilities          []LiabilityData           `json:"liabilities"`
	RecurringRules       []RecurringRuleData       `json:"recurringRules"`
	RecurringOccurrences []RecurringOccurrenceData `json:"recurringOccurrences"`
	Baseline             *BaselineData             `json:"baseline,omitempty"`
}

type AccountData struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Type              string `json:"type"`
	Institution       string `json:"institution"`
	IncludeInNetWorth bool   `json:"includeInNetWorth"`
	BalanceFen        int64  `json:"balanceFen"`
}

type CategoryData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type MerchantRuleData struct {
	ID         string `json:"id"`
	Merchant   string `json:"merchant"`
	CategoryID string `json:"categoryId"`
	Priority   int    `json:"priority"`
	Enabled    bool   `json:"enabled"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type TransactionData struct {
	ID                   string  `json:"id"`
	Merchant             string  `json:"merchant"`
	Note                 string  `json:"note,omitempty"`
	Kind                 string  `json:"kind"`
	Status               string  `json:"status"`
	AmountFen            int64   `json:"amountFen"`
	SourceAccountID      string  `json:"sourceAccountId"`
	DestinationAccountID *string `json:"destinationAccountId,omitempty"`
	CategoryID           *string `json:"categoryId,omitempty"`
	OccurredAt           string  `json:"occurredAt"`
	CreatedAt            string  `json:"createdAt"`
	Version              int64   `json:"version"`
}

type BudgetData struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Period   string `json:"period"`
	LimitFen int64  `json:"limitFen"`
}

type GoalData struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	TargetFen int64  `json:"targetFen"`
	SavedFen  int64  `json:"savedFen"`
	DueAt     string `json:"dueAt"`
}

type StatementData struct {
	ID               string `json:"id"`
	AccountID        string `json:"accountId"`
	Period           string `json:"period"`
	DueAt            string `json:"dueAt"`
	OpeningAmountFen int64  `json:"openingAmountFen"`
	TotalFen         int64  `json:"totalFen"`
	PaidFen          int64  `json:"paidFen"`
	Status           string `json:"status"`
	Version          int64  `json:"version"`
}

type LiabilityData struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	BalanceFen        int64  `json:"balanceFen"`
	MonthlyPaymentFen int64  `json:"monthlyPaymentFen"`
	NextDueAt         string `json:"nextDueAt"`
}

type RecurringRuleData struct {
	ID               string `json:"id"`
	Kind             string `json:"kind"`
	Frequency        string `json:"frequency"`
	Interval         int    `json:"interval"`
	LocalTime        string `json:"localTime"`
	Weekday          *int   `json:"weekday,omitempty"`
	Monthday         *int   `json:"monthday,omitempty"`
	Timezone         string `json:"timezone"`
	Merchant         string `json:"merchant"`
	AmountFen        int64  `json:"amountFen"`
	AccountID        string `json:"accountId"`
	CategoryID       string `json:"categoryId"`
	StartDate        string `json:"startDate"`
	EndDate          string `json:"endDate,omitempty"`
	Enabled          bool   `json:"enabled"`
	NextOccurrenceAt string `json:"nextOccurrenceAt,omitempty"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}

type RecurringOccurrenceData struct {
	ID                  string  `json:"id"`
	RuleID              string  `json:"ruleId"`
	ScheduledAt         string  `json:"scheduledAt"`
	IdempotencyKey      string  `json:"idempotencyKey"`
	Status              string  `json:"status"`
	Version             int64   `json:"version"`
	TransactionPublicID *string `json:"transactionId,omitempty"`
	ConfirmedAt         string  `json:"confirmedAt,omitempty"`
	SkippedAt           string  `json:"skippedAt,omitempty"`
	CreatedAt           string  `json:"createdAt"`
	UpdatedAt           string  `json:"updatedAt"`
}

type BaselineData struct {
	MonthlyIncomeFen     int64  `json:"monthlyIncomeFen"`
	MonthlyFixedCostsFen int64  `json:"monthlyFixedCostsFen"`
	MonthlyGoalFen       int64  `json:"monthlyGoalFen"`
	UpdatedAt            string `json:"updatedAt"`
}

type Snapshot struct {
	Scope   string       `json:"scope"`
	Profile *ProfileData `json:"profile,omitempty"`
	Book    *BookData    `json:"book,omitempty"`
}

func formatTime(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func formatDate(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format("2006-01-02")
}

func formatDatePointer(value *time.Time) string {
	if value == nil {
		return ""
	}
	return formatDate(*value)
}
