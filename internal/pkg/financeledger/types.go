package financeledger

type AccountRequest struct {
	Name               string   `json:"name"`
	Type               string   `json:"type"`
	Institution        string   `json:"institution"`
	OpeningBalanceFen  int64    `json:"openingBalanceFen"`
	LastFour           string   `json:"lastFour"`
	RecognitionAliases []string `json:"recognitionAliases"`
}
type AccountRuleRequest struct {
	IncludeInNetWorth bool `json:"includeInNetWorth"`
}
type AccountPatchRequest struct {
	Name               *string   `json:"name"`
	Type               *string   `json:"type"`
	Institution        *string   `json:"institution"`
	BalanceFen         *int64    `json:"balanceFen"`
	LastFour           *string   `json:"lastFour"`
	RecognitionAliases *[]string `json:"recognitionAliases"`
	IncludeInNetWorth  *bool     `json:"includeInNetWorth"`
}
type AccountResponse struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	Type               string   `json:"type"`
	Institution        string   `json:"institution"`
	BalanceFen         int64    `json:"balanceFen"`
	LastFour           string   `json:"lastFour"`
	RecognitionAliases []string `json:"recognitionAliases"`
	IncludeInNetWorth  bool     `json:"includeInNetWorth"`
	TypeEditable       bool     `json:"typeEditable"`
}
type CategoryResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}
type CategoryRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}
type TransactionRequest struct {
	Merchant             string `json:"merchant"`
	Note                 string `json:"note"`
	Kind                 string `json:"kind"`
	AmountFen            int64  `json:"amountFen"`
	SourceAccountID      string `json:"sourceAccountId"`
	DestinationAccountID string `json:"destinationAccountId"`
	CategoryID           string `json:"categoryId"`
	OccurredAt           string `json:"occurredAt"`
	Version              int64  `json:"version"`
}
type TransactionResponse struct {
	RepaymentLink        string `json:"repaymentLink,omitempty"`
	StatementID          string `json:"statementId,omitempty"`
	ID                   string `json:"id"`
	Merchant             string `json:"merchant"`
	Note                 string `json:"note,omitempty"`
	Kind                 string `json:"kind"`
	Status               string `json:"status"`
	AmountFen            int64  `json:"amountFen"`
	AccountName          string `json:"accountName"`
	Category             string `json:"category"`
	SourceAccountID      string `json:"sourceAccountId"`
	DestinationAccountID string `json:"destinationAccountId,omitempty"`
	CategoryID           string `json:"categoryId,omitempty"`
	OccurredAt           string `json:"occurredAt"`
	CreatedAt            string `json:"createdAt"`
	DeletedAt            string `json:"deletedAt,omitempty"`
	Version              int64  `json:"version"`
}
type TransactionQuery struct {
	Status, Category, CategoryID, Month string
}
type TransactionSummary struct {
	IncomeFen int64 `json:"incomeFen"`
	SpentFen  int64 `json:"spentFen"`
}
type TransactionList struct {
	Summary    TransactionSummary    `json:"summary"`
	Items      []TransactionResponse `json:"items"`
	NextCursor string                `json:"nextCursor,omitempty"`
}
