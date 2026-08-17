package financereporting

type SafeToSpend struct {
	AmountFen           int64  `json:"amountFen"`
	Status              string `json:"status"`
	IncomeFen           int64  `json:"incomeFen"`
	FixedCostsFen       int64  `json:"fixedCostsFen"`
	CardRepaymentsFen   int64  `json:"cardRepaymentsFen"`
	GoalContributionFen int64  `json:"goalContributionFen"`
	DaysRemaining       int    `json:"daysRemaining"`
	Explanation         string `json:"explanation"`
}
type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Tone   string `json:"tone"`
	Route  string `json:"route"`
}
type Transaction struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Merchant    string `json:"merchant"`
	Category    string `json:"category"`
	AmountFen   int64  `json:"amountFen"`
	AccountName string `json:"accountName"`
	OccurredAt  string `json:"occurredAt"`
	Status      string `json:"status"`
	Note        string `json:"note,omitempty"`
}
type Book struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Role string `json:"role"`
}
type HomeSnapshot struct {
	Book               Book          `json:"book"`
	SafeToSpend        SafeToSpend   `json:"safeToSpend"`
	Tasks              []Task        `json:"tasks"`
	RecentTransactions []Transaction `json:"recentTransactions"`
	WeeklySpentFen     int64         `json:"weeklySpentFen"`
}
type CategorySummary struct {
	Name      string `json:"name"`
	AmountFen int64  `json:"amountFen"`
	Percent   int    `json:"percent"`
}
type WeeklyReport struct {
	WeekLabel       string            `json:"weekLabel"`
	Status          string            `json:"status"`
	SpentFen        int64             `json:"spentFen"`
	ChangePercent   int               `json:"changePercent"`
	TopCategory     string            `json:"topCategory"`
	Insight         string            `json:"insight"`
	Action          string            `json:"action"`
	CategorySummary []CategorySummary `json:"categorySummary"`
}
type AnalyticsSnapshot struct {
	Title   string           `json:"title"`
	Summary string           `json:"summary"`
	Points  []AnalyticsPoint `json:"points"`
}
type AnalyticsPoint struct {
	Label     string `json:"label"`
	AmountFen int64  `json:"amountFen"`
}
type ActionRequest struct {
	Action string `json:"action"`
}
