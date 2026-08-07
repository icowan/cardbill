package financerecognition

import (
	"context"
	"time"
)

type CreateInput struct {
	Text     string
	MIMEType string
	Data     []byte
}

type JobResponse struct {
	ID           string          `json:"id"`
	Kind         string          `json:"kind"`
	Status       string          `json:"status"`
	Progress     int             `json:"progress"`
	Attempt      int             `json:"attempt"`
	ErrorCode    string          `json:"errorCode,omitempty"`
	ErrorMessage string          `json:"errorMessage,omitempty"`
	Drafts       []DraftResponse `json:"drafts"`
}

type DraftResponse struct {
	ID               string  `json:"id"`
	Merchant         string  `json:"merchant"`
	Note             string  `json:"note,omitempty"`
	AmountFen        int64   `json:"amountFen"`
	OccurredAt       string  `json:"occurredAt,omitempty"`
	AccountPublicID  string  `json:"accountPublicId,omitempty"`
	CategoryPublicID string  `json:"categoryPublicId,omitempty"`
	ConfidenceBPS    int     `json:"confidenceBps"`
	Confidence       float64 `json:"confidence"`
	DuplicateOf      *string `json:"duplicateOf,omitempty"`
	Selected         bool    `json:"selected"`
	Version          int64   `json:"version"`
}

type DraftPatchRequest struct {
	Version          int64   `json:"version"`
	Merchant         *string `json:"merchant,omitempty"`
	Note             *string `json:"note,omitempty"`
	AmountFen        *int64  `json:"amountFen,omitempty"`
	OccurredAt       *string `json:"occurredAt,omitempty"`
	AccountPublicID  *string `json:"accountPublicId,omitempty"`
	CategoryPublicID *string `json:"categoryPublicId,omitempty"`
	ConfidenceBPS    *int    `json:"confidenceBps,omitempty"`
	DuplicateOf      *string `json:"duplicateOf,omitempty"`
	Selected         *bool   `json:"selected,omitempty"`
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
	OccurredAt           time.Time
}

type LedgerTransactionResult struct {
	ID         string    `json:"id"`
	Merchant   string    `json:"merchant"`
	AmountFen  int64     `json:"amountFen"`
	OccurredAt time.Time `json:"occurredAt"`
	Status     string    `json:"status"`
}

type ConfirmResponse struct {
	Job          *JobResponse              `json:"job"`
	Transactions []LedgerTransactionResult `json:"transactions"`
}

type LedgerWriter interface {
	CreateTransaction(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input LedgerTransaction) (*LedgerTransactionResult, error)
}

type BookResolver interface {
	ResolveBookID(ctx context.Context, accountID uint, bookPublicID string, write bool) (uint, error)
}
