package financeonboarding

type CompleteRequest struct {
	PrimaryGoal string           `json:"primaryGoal"`
	Book        BookRequest      `json:"book"`
	Baseline    BaselineRequest  `json:"baseline"`
	Accounts    []AccountRequest `json:"accounts"`
	Reminders   ReminderRequest  `json:"reminders"`
}

type BookRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type BaselineRequest struct {
	MonthlyIncomeFen     int64 `json:"monthlyIncomeFen"`
	MonthlyFixedCostsFen int64 `json:"monthlyFixedCostsFen"`
	MonthlyGoalFen       int64 `json:"monthlyGoalFen"`
}

type AccountRequest struct {
	Name              string `json:"name"`
	Type              string `json:"type"`
	Institution       string `json:"institution"`
	OpeningBalanceFen int64  `json:"openingBalanceFen"`
}

type ReminderRequest struct {
	WeeklyReportReminder  bool              `json:"weeklyReportReminder"`
	CardDueReminder       bool              `json:"cardDueReminder"`
	SubscriptionDecisions map[string]string `json:"subscriptionDecisions"`
}

type CompleteResponse struct {
	Book        BookResponse      `json:"book"`
	PrimaryGoal string            `json:"primaryGoal"`
	Accounts    []AccountResponse `json:"accounts"`
	Status      string            `json:"status"`
}

type BookResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Role     string `json:"role"`
	Timezone string `json:"timezone,omitempty"`
	Currency string `json:"currency,omitempty"`
	Version  int64  `json:"version,omitempty"`
}

type AccountResponse struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Type              string `json:"type"`
	Institution       string `json:"institution"`
	OpeningBalanceFen int64  `json:"openingBalanceFen"`
}
