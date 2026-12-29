package financeimport

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/icowan/cardbill/internal/repository/types"
)

const (
	SourceAuto    Source = "auto"
	SourceWeChat  Source = "wechat"
	SourceAlipay  Source = "alipay"
	SourceGeneric Source = "generic"

	KindExpense = "expense"
	KindIncome  = "income"

	AmountUnitYuan = "yuan"
	AmountUnitFen  = "fen"
)

var (
	ErrInvalidInput                  = errors.New("finance import input is invalid")
	ErrUnsupportedFormat             = errors.New("finance import format is unsupported")
	ErrFeatureUnavailable            = errors.New("finance import feature is unavailable")
	ErrParseTimeout                  = errors.New("finance import parsing timed out")
	ErrStateNotFound                 = errors.New("finance import state not found")
	ErrStateStoreNotConfigured       = errors.New("finance import durable state store is not configured")
	ErrDuplicateCheckerNotConfigured = errors.New("finance import duplicate checker is not configured")
	ErrUnsupportedJobKind            = errors.New("finance import worker received unsupported job kind")
)

type Source string

type BookSettings struct {
	InternalID uint
	PublicID   string
	Timezone   string
	Currency   string
}

// BookResolver is supplied by the application composition root. The write
// flag lets the import service enforce editor access before changing a job.
type BookResolver interface {
	Resolve(ctx context.Context, accountID uint, bookPublicID string, write bool) (BookSettings, error)
}

// InternalBookResolver resolves a leased job's internal book ID. It is kept
// separate because a worker already received an authorized job from storage.
type InternalBookResolver interface {
	ResolveInternal(ctx context.Context, accountID, bookID uint) (BookSettings, error)
}

type Mapping struct {
	OccurredAtColumn   string `json:"occurredAt"`
	SignedAmountColumn string `json:"signedAmount"`
	IncomeColumn       string `json:"income"`
	OutcomeColumn      string `json:"outcome"`
	MerchantColumn     string `json:"merchant"`
	DescriptionColumn  string `json:"description"`
	ExternalIDColumn   string `json:"externalId"`
	AccountColumn      string `json:"account"`
	CategoryColumn     string `json:"category"`
	CurrencyColumn     string `json:"currency"`
	SourceCurrency     string `json:"sourceCurrency"`
	AmountUnit         string `json:"amountUnit"`
	Delimiter          string `json:"delimiter"`
	DirectionColumn    string `json:"direction"`
}

type CreateRequest struct {
	File              io.Reader
	MIMEType          string
	Source            Source
	DefaultAccountID  string
	DefaultCategoryID string
	SourceCurrency    string
	Mapping           Mapping
}

type MappingRequest struct {
	Source            Source  `json:"source"`
	DefaultAccountID  string  `json:"defaultAccountId"`
	DefaultCategoryID string  `json:"defaultCategoryId"`
	SourceCurrency    string  `json:"sourceCurrency"`
	Mapping           Mapping `json:"mapping"`
}

type ConfirmRequest struct {
	DraftIDs []string `json:"draftIds"`
}

type RecognitionInput struct {
	MIMEType string
	Data     []byte
	Book     BookSettings
}

// RecognitionParser is the only PDF processing boundary. Import never
// interprets PDF bytes itself.
type RecognitionParser interface {
	Parse(ctx context.Context, input RecognitionInput) (*ParseResult, error)
}

type ParsedRow struct {
	RowNumber        int
	Source           Source
	ExternalID       string
	Merchant         string
	Description      string
	AmountFen        int64
	Kind             string
	OccurredAt       time.Time
	AccountPublicID  string
	CategoryPublicID string
	Currency         string
}

type ParseResult struct {
	Rows           []ParsedRow
	Errors         []RowError
	TotalRows      int
	DetectedSource Source
}

type RowError struct {
	Row     int    `json:"row"`
	Field   string `json:"field,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Limits struct {
	MaxBytes                 int64
	MaxRows                  int
	MaxColumns               int
	MaxCellBytes             int
	MaxXLSXEntries           int
	MaxXLSXUncompressedBytes uint64
	Timeout                  time.Duration
}

func DefaultLimits() Limits {
	return Limits{
		MaxBytes:                 10 * 1024 * 1024,
		MaxRows:                  10000,
		MaxColumns:               128,
		MaxCellBytes:             64 * 1024,
		MaxXLSXEntries:           256,
		MaxXLSXUncompressedBytes: 64 * 1024 * 1024,
		Timeout:                  10 * time.Second,
	}
}

const MaxExternalIDBytes = 256

type DuplicateRequest struct {
	AccountID   uint
	BookID      string
	Source      Source
	ExternalID  string
	Fingerprint string
	AmountFen   int64
	OccurredAt  time.Time
	Description string
}

type DuplicateChecker interface {
	Check(ctx context.Context, request DuplicateRequest) (duplicateOf string, err error)
}

type NoopDuplicateChecker struct{}

func (NoopDuplicateChecker) Check(context.Context, DuplicateRequest) (string, error) {
	return "", nil
}

type LedgerWriteRequest struct {
	BookID         string
	IdempotencyKey string
	BodyHash       string
	Kind           string
	Merchant       string
	Note           string
	AmountFen      int64
	AccountID      string
	CategoryID     string
	OccurredAt     time.Time
}

type LedgerWriteResult struct {
	TransactionPublicID string
}

type LedgerWriter interface {
	Write(ctx context.Context, accountID uint, request LedgerWriteRequest) (LedgerWriteResult, error)
}

type Stats struct {
	TotalRows int `json:"total"`
	Imported  int `json:"imported"`
	Skipped   int `json:"skipped"`
	Failed    int `json:"failed"`
}

type JobResponse struct {
	ID           string                          `json:"id"`
	Kind         types.FinanceIngestionJobKind   `json:"kind"`
	Status       types.FinanceIngestionJobStatus `json:"status"`
	Progress     int                             `json:"progress"`
	Source       Source                          `json:"source,omitempty"`
	MIMEType     string                          `json:"mimeType,omitempty"`
	SizeBytes    int64                           `json:"sizeBytes,omitempty"`
	SHA256       string                          `json:"sha256,omitempty"`
	ErrorCode    string                          `json:"errorCode,omitempty"`
	ErrorMessage string                          `json:"errorMessage,omitempty"`
	Stats        Stats                           `json:"stats"`
	CreatedAt    time.Time                       `json:"createdAt"`
	UpdatedAt    time.Time                       `json:"updatedAt"`
}

type DraftResponse struct {
	ID               string     `json:"id"`
	Row              int        `json:"row,omitempty"`
	Source           Source     `json:"source,omitempty"`
	ExternalID       string     `json:"externalId,omitempty"`
	Fingerprint      string     `json:"fingerprint,omitempty"`
	Kind             string     `json:"kind"`
	Merchant         string     `json:"merchant"`
	Note             string     `json:"note"`
	AmountFen        int64      `json:"amountFen"`
	OccurredAt       *time.Time `json:"occurredAt,omitempty"`
	AccountPublicID  string     `json:"accountId"`
	CategoryPublicID string     `json:"categoryId"`
	DuplicateOf      *string    `json:"duplicateOf,omitempty"`
	Selected         bool       `json:"selected"`
	Version          int64      `json:"version"`
}

type PreviewResponse struct {
	Job       JobResponse     `json:"job"`
	Drafts    []DraftResponse `json:"drafts"`
	RowErrors []RowError      `json:"rowErrors"`
	Stats     Stats           `json:"stats"`
}

type ConfirmResponse struct {
	Job            JobResponse `json:"job"`
	Imported       int         `json:"imported"`
	Skipped        int         `json:"skipped"`
	Failed         int         `json:"failed"`
	TransactionIDs []string    `json:"transactionIds,omitempty"`
	RowErrors      []RowError  `json:"rowErrors,omitempty"`
}

type Service interface {
	Create(ctx context.Context, accountID uint, bookPublicID string, request CreateRequest) (*JobResponse, error)
	GetJob(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*JobResponse, error)
	Preview(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (*PreviewResponse, error)
	UpdateMapping(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, request MappingRequest) (*PreviewResponse, error)
	Confirm(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, request ConfirmRequest) (*ConfirmResponse, error)
	Cancel(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) error
	ProcessLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID string) error
	FailLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID, errorCode, errorMessage string) error
}
