package financerecognition

import (
	"context"
	"errors"
	"time"
)

const (
	CodeProviderTimeout         = "provider_timeout"
	CodeProviderUnavailable     = "provider_unavailable"
	CodeInvalidProviderReply    = "invalid_provider_response"
	CodeInvalidSource           = "invalid_source"
	CodeNoTransactionCandidates = "no_transaction_candidates"
)

var (
	ErrFeatureUnavailable = errors.New("recognition feature unavailable")
	ErrInvalidSource      = errors.New("recognition source is invalid")
	ErrInvalidResponse    = errors.New("recognition provider response is invalid")
)

// Config contains only provider connection settings. Model selection is always
// supplied by the caller; the provider does not choose a fallback model.
type Config struct {
	Enabled bool
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

type RetentionPreference string

const (
	RetentionDeleteAfterProcessing RetentionPreference = "delete_after_processing"
	RetentionKeep30Days            RetentionPreference = "keep_30_days"
)

const (
	RetentionKeepDuration    = 30 * 24 * time.Hour
	RetentionFailureDuration = 24 * time.Hour
)

type RetentionResolver interface {
	ResolveOriginalImageRetention(ctx context.Context, accountID uint) (RetentionPreference, error)
}

func (retention RetentionPreference) Valid() bool {
	return retention == RetentionDeleteAfterProcessing || retention == RetentionKeep30Days
}

// Input is either clipboard text or one image/PDF payload.
type Input struct {
	Text       string
	MIMEType   string
	Data       []byte
	DataURL    string
	References ReferenceContext
}

type AccountReference struct {
	Ref         string   `json:"ref"`
	Name        string   `json:"name"`
	Institution string   `json:"institution,omitempty"`
	Type        string   `json:"type"`
	LastFour    string   `json:"lastFour,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
}

type CategoryReference struct {
	Ref  string `json:"ref"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type ReferenceContext struct {
	Accounts   []AccountReference  `json:"accounts"`
	Categories []CategoryReference `json:"categories"`
}

// Candidate is the validated, provider-independent recognition result.
type Candidate struct {
	Kind                  string
	Merchant              string
	Note                  string
	AmountFen             int64
	OccurredAt            time.Time
	ConfidenceBPS         int
	AccountRef            string
	CategoryRef           string
	SuggestedCategoryName string
}

type Result struct {
	Candidates []Candidate
}

type Provider interface {
	Recognize(ctx context.Context, input Input) (*Result, error)
}

// RecognitionProvider is kept as a descriptive alias for adapters.
type RecognitionProvider = Provider

type ProviderError struct {
	Code       string
	Message    string
	Retryable  bool
	HTTPStatus int
	Cause      error
}

func (e *ProviderError) Error() string { return e.Message }
func (e *ProviderError) Unwrap() error { return e.Cause }
