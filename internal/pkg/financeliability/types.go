package financeliability

type StatementRequest struct {
	ID               string `json:"id"`
	AccountID        string `json:"accountId"`
	Period           string `json:"period"`
	DueAt            string `json:"dueAt"`
	OpeningAmountFen int64  `json:"openingAmountFen"`
	TotalFen         int64  `json:"totalFen"`
}
type StatementResponse struct {
	ID       string `json:"id"`
	CardID   string `json:"cardId"`
	Period   string `json:"period"`
	DueAt    string `json:"dueAt"`
	TotalFen int64  `json:"totalFen"`
	PaidFen  int64  `json:"paidFen"`
	Status   string `json:"status"`
	Version  int64  `json:"version"`
}
type RepaymentRequest struct {
	AmountFen  int64  `json:"amountFen"`
	OccurredAt string `json:"occurredAt"`
}
type LiabilityResponse struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	BalanceFen        int64  `json:"balanceFen"`
	MonthlyPaymentFen int64  `json:"monthlyPaymentFen"`
	NextDueAt         string `json:"nextDueAt"`
}
type LiabilityRequest struct {
	Name              string `json:"name"`
	BalanceFen        int64  `json:"balanceFen"`
	MonthlyPaymentFen int64  `json:"monthlyPaymentFen"`
	NextDueAt         string `json:"nextDueAt"`
}
type LiabilityPatchRequest struct {
	Name              *string `json:"name"`
	BalanceFen        *int64  `json:"balanceFen"`
	MonthlyPaymentFen *int64  `json:"monthlyPaymentFen"`
	NextDueAt         *string `json:"nextDueAt"`
}
