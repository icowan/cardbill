package financereporting

type SafeToSpend struct {
	MonthlySpentFen     int64  `json:"monthlySpentFen"`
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
	RepaymentLink string `json:"repaymentLink,omitempty"`
	StatementID   string `json:"statementId,omitempty"`
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Merchant      string `json:"merchant"`
	Category      string `json:"category"`
	AmountFen     int64  `json:"amountFen"`
	AccountName   string `json:"accountName"`
	OccurredAt    string `json:"occurredAt"`
	Status        string `json:"status"`
	Note          string `json:"note,omitempty"`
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
type DailyAmount struct {
	Date      string `json:"date"`
	AmountFen int64  `json:"amountFen"`
}
type WeeklyReport struct {
	IncomeFen        int64             `json:"incomeFen"`
	PreviousSpentFen int64             `json:"previousSpentFen"`
	Daily            []DailyAmount     `json:"daily"`
	WeekLabel        string            `json:"weekLabel"`
	Status           string            `json:"status"`
	SpentFen         int64             `json:"spentFen"`
	ChangePercent    int               `json:"changePercent"`
	TopCategory      string            `json:"topCategory"`
	Insight          string            `json:"insight"`
	Action           string            `json:"action"`
	CategorySummary  []CategorySummary `json:"categorySummary"`
}
type Period struct {
	Period           string `json:"period"`
	IncomeFen        int64  `json:"incomeFen"`
	SpentFen         int64  `json:"spentFen"`
	BalanceFen       int64  `json:"balanceFen"`
	TransactionCount int64  `json:"transactionCount"`
}
type AnalyticsSnapshot struct {
	Periods  []Period         `json:"periods,omitempty"`
	TotalFen int64            `json:"totalFen"`
	Title    string           `json:"title"`
	Summary  string           `json:"summary"`
	Points   []AnalyticsPoint `json:"points"`
}
type AnalyticsPoint struct {
	Label     string `json:"label"`
	AmountFen int64  `json:"amountFen"`
}
type ActionRequest struct {
	Action string `json:"action"`
}
