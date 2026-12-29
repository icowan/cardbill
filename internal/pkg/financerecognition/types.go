package financerecognition

import (
	"context"
	"time"
)

type CreateInput struct {
	Source   string
	Text     string
	MIMEType string
	Data     []byte
}

type ListJobsRequest struct {
	Statuses []string
	Limit    int
}

type JobErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type JobSummaryResponse struct {
	ID            string            `json:"id"`
	Kind          string            `json:"kind"`
	Source        string            `json:"source"`
	Status        string            `json:"status"`
	Progress      int               `json:"progress"`
	Attempt       int               `json:"attempt"`
	CreatedAt     string            `json:"createdAt"`
	UpdatedAt     string            `json:"updatedAt"`
	NextAttemptAt string            `json:"nextAttemptAt,omitempty"`
	ErrorCode     string            `json:"errorCode,omitempty"`
	ErrorMessage  string            `json:"errorMessage,omitempty"`
	Error         *JobErrorResponse `json:"error,omitempty"`
}

type JobResponse struct {
	ID            string            `json:"id"`
	Kind          string            `json:"kind"`
	Source        string            `json:"source"`
	Status        string            `json:"status"`
	Progress      int               `json:"progress"`
	Attempt       int               `json:"attempt"`
	CreatedAt     string            `json:"createdAt"`
	UpdatedAt     string            `json:"updatedAt"`
	NextAttemptAt string            `json:"nextAttemptAt,omitempty"`
	ErrorCode     string            `json:"errorCode,omitempty"`
	ErrorMessage  string            `json:"errorMessage,omitempty"`
	Error         *JobErrorResponse `json:"error,omitempty"`
	Drafts        []DraftResponse   `json:"drafts"`
}

type DraftResponse struct {
	ID                         string  `json:"id"`
	Kind                       string  `json:"kind"`
	Merchant                   string  `json:"merchant"`
	Note                       string  `json:"note,omitempty"`
	AmountFen                  int64   `json:"amountFen"`
	OccurredAt                 string  `json:"occurredAt,omitempty"`
	AccountPublicID            string  `json:"accountPublicId,omitempty"`
	DestinationAccountPublicID string  `json:"destinationAccountPublicId,omitempty"`
	CategoryPublicID           string  `json:"categoryPublicId,omitempty"`
	SuggestedCategoryName      string  `json:"suggestedCategoryName,omitempty"`
	StatementPublicID          string  `json:"statementPublicId,omitempty"`
	ConfidenceBPS              int     `json:"confidenceBps"`
	Confidence                 float64 `json:"confidence"`
	DuplicateOf                *string `json:"duplicateOf,omitempty"`
	Selected                   bool    `json:"selected"`
	Version                    int64   `json:"version"`
}

type DraftPatchRequest struct {
	Version                    int64   `json:"version"`
	Kind                       *string `json:"kind,omitempty"`
	Merchant                   *string `json:"merchant,omitempty"`
	Note                       *string `json:"note,omitempty"`
	AmountFen                  *int64  `json:"amountFen,omitempty"`
	OccurredAt                 *string `json:"occurredAt,omitempty"`
	AccountPublicID            *string `json:"accountPublicId,omitempty"`
	DestinationAccountPublicID *string `json:"destinationAccountPublicId,omitempty"`
	CategoryPublicID           *string `json:"categoryPublicId,omitempty"`
	StatementPublicID          *string `json:"statementPublicId,omitempty"`
	ConfidenceBPS              *int    `json:"confidenceBps,omitempty"`
	DuplicateOf                *string `json:"duplicateOf,omitempty"`
	Selected                   *bool   `json:"selected,omitempty"`
}

type ConfirmRequest struct {
	DraftIDs []string `json:"draftIds,omitempty"`
}

type LedgerTransaction struct {
	Merchant             string
	Note                 string
	Kind                 string
	AmountFen            int64
	SourceAccountID      string
	DestinationAccountID string
	CategoryID           string
	StatementID          string
	OccurredAt           time.Time
}

type LedgerTransactionValidation struct {
	Transaction    LedgerTransaction
	IdempotencyKey string
	BodyHash       string
}

type LedgerTransactionResult struct {
	RepaymentLink string    `json:"repaymentLink,omitempty"`
	StatementID   string    `json:"statementId,omitempty"`
	ID            string    `json:"id"`
	Merchant      string    `json:"merchant"`
	AmountFen     int64     `json:"amountFen"`
	OccurredAt    time.Time `json:"occurredAt"`
	Status        string    `json:"status"`
}

type ConfirmResponse struct {
	Job          *JobResponse              `json:"job"`
	Transactions []LedgerTransactionResult `json:"transactions"`
}

type LedgerWriter interface {
	ValidateTransactions(ctx context.Context, accountID uint, bookPublicID string, inputs []LedgerTransactionValidation, requireExisting bool) error
	CreateTransaction(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input LedgerTransaction) (*LedgerTransactionResult, error)
	RecordStatementRepayment(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input LedgerTransaction) (*LedgerTransactionResult, error)
}

type BookResolver interface {
	ResolveBookID(ctx context.Context, accountID uint, bookPublicID string, write bool) (uint, error)
}
