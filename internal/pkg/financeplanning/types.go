package financeplanning

type BaselineRequest struct {
	MonthlyIncomeFen     int64 `json:"monthlyIncomeFen"`
	MonthlyFixedCostsFen int64 `json:"monthlyFixedCostsFen"`
	MonthlyGoalFen       int64 `json:"monthlyGoalFen"`
}
type BaselineResponse struct {
	MonthlyIncomeFen     int64 `json:"monthlyIncomeFen"`
	MonthlyFixedCostsFen int64 `json:"monthlyFixedCostsFen"`
	MonthlyGoalFen       int64 `json:"monthlyGoalFen"`
}
type BudgetRequest struct {
	ID         string `json:"id"`
	CategoryID string `json:"categoryId"`
	Category   string `json:"category"`
	LimitFen   int64  `json:"limitFen"`
	Period     string `json:"period"`
}
type BudgetResponse struct {
	ID         string `json:"id"`
	CategoryID string `json:"categoryId"`
	Category   string `json:"category"`
	LimitFen   int64  `json:"limitFen"`
	SpentFen   int64  `json:"spentFen"`
	Period     string `json:"period"`
}
type GoalRequest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	TargetFen int64  `json:"targetFen"`
	SavedFen  int64  `json:"savedFen"`
	DueAt     string `json:"dueAt"`
}
type GoalResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	TargetFen int64  `json:"targetFen"`
	SavedFen  int64  `json:"savedFen"`
	DueAt     string `json:"dueAt"`
}
