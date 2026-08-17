package financerecognition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const (
	maxProviderResponseBytes = 1 << 20
	maxCandidates            = 100
)

type openAIProvider struct {
	model   string
	timeout time.Duration
	call    endpoint.Endpoint
}

func NewOpenAIProvider(config Config, clientOptions ...kithttp.ClientOption) (Provider, error) {
	if err := validateConfig(config); err != nil {
		return nil, err
	}
	target, err := completionURL(config.BaseURL)
	if err != nil {
		return nil, err
	}
	options := []kithttp.ClientOption{
		kithttp.SetClient(defaultHTTPClient(config.Timeout)),
		kithttp.ClientBefore(func(ctx context.Context, request *http.Request) context.Context {
			request.Header.Set("Authorization", "Bearer "+config.APIKey)
			request.Header.Set("Accept", "application/json")
			return ctx
		}),
	}
	options = append(options, clientOptions...)
	return &openAIProvider{
		model:   config.Model,
		timeout: config.Timeout,
		call:    kithttp.NewClient(http.MethodPost, target, kithttp.EncodeJSONRequest, decodeCompletionResponse, options...).Endpoint(),
	}, nil
}

func defaultHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: otelhttp.NewTransport(http.DefaultTransport)}
}

func completionURL(base string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(base), "/") + "/chat/completions")
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("recognition provider base URL is invalid")
	}
	return parsed, nil
}

func (p *openAIProvider) Recognize(ctx context.Context, input Input) (*Result, error) {
	parts, err := contentParts(input)
	if err != nil {
		return nil, &ProviderError{Code: CodeInvalidSource, Message: "识别输入无效", Retryable: false, Cause: err}
	}
	if len(input.References.Accounts) != 0 || len(input.References.Categories) != 0 {
		referencePart, err := referenceContextPart(input.References)
		if err != nil {
			return nil, &ProviderError{Code: CodeInvalidSource, Message: "识别引用上下文无效", Retryable: false, Cause: err}
		}
		parts = append([]contentPart{referencePart}, parts...)
	}
	request := chatCompletionRequest{
		Model: p.model,
		Messages: []chatMessage{
			{Role: "system", Content: []contentPart{{Type: "text", Text: systemPrompt}}},
			{Role: "user", Content: parts},
		},
		ResponseFormat: responseFormat{Type: "json_object"},
	}
	callCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	response, err := p.call(callCtx, request)
	if err != nil {
		if errors.Is(callCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &ProviderError{Code: CodeProviderTimeout, Message: "识别服务请求超时", Retryable: true, Cause: err}
		}
		var providerErr *ProviderError
		if errors.As(err, &providerErr) {
			return nil, providerErr
		}
		return nil, &ProviderError{Code: CodeProviderUnavailable, Message: "识别服务暂时不可用", Retryable: true, Cause: err}
	}
	completion, ok := response.(*completionResponse)
	if !ok || len(completion.Choices) == 0 || strings.TrimSpace(completion.Choices[0].Message.Content) == "" {
		return nil, &ProviderError{Code: CodeInvalidProviderReply, Message: "识别服务返回无效结果", Retryable: false, Cause: ErrInvalidResponse}
	}
	result, err := decodeStructuredResult(completion.Choices[0].Message.Content)
	if err != nil {
		return nil, &ProviderError{Code: CodeInvalidProviderReply, Message: "识别服务返回无效结果", Retryable: false, Cause: err}
	}
	return result, nil
}

func referenceContextPart(references ReferenceContext) (contentPart, error) {
	if len(references.Accounts) > 100 || len(references.Categories) > 200 {
		return contentPart{}, ErrInvalidSource
	}
	accountRefs := make(map[string]struct{}, len(references.Accounts))
	for _, account := range references.Accounts {
		if strings.TrimSpace(account.Ref) == "" || utf8.RuneCountInString(account.Ref) > 64 || utf8.RuneCountInString(account.Name) > 128 || utf8.RuneCountInString(account.Institution) > 128 || utf8.RuneCountInString(account.Type) > 32 || utf8.RuneCountInString(account.LastFour) > 4 || len(account.Aliases) > 10 {
			return contentPart{}, ErrInvalidSource
		}
		if _, exists := accountRefs[account.Ref]; exists {
			return contentPart{}, ErrInvalidSource
		}
		accountRefs[account.Ref] = struct{}{}
		for _, alias := range account.Aliases {
			if utf8.RuneCountInString(alias) > 32 {
				return contentPart{}, ErrInvalidSource
			}
		}
	}
	categoryRefs := make(map[string]struct{}, len(references.Categories))
	for _, category := range references.Categories {
		if strings.TrimSpace(category.Ref) == "" || utf8.RuneCountInString(category.Ref) > 64 || utf8.RuneCountInString(category.Name) > 64 || (category.Kind != "expense" && category.Kind != "income") {
			return contentPart{}, ErrInvalidSource
		}
		if _, exists := categoryRefs[category.Ref]; exists {
			return contentPart{}, ErrInvalidSource
		}
		categoryRefs[category.Ref] = struct{}{}
	}
	encoded, err := json.Marshal(references)
	if err != nil {
		return contentPart{}, ErrInvalidSource
	}
	return contentPart{Type: "text", Text: "Allowed account and category references for this request only. Use only these refs and never copy names into ref fields: " + string(encoded)}, nil
}

func decodeCompletionResponse(_ context.Context, response *http.Response) (interface{}, error) {
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		retryable := response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError
		return nil, &ProviderError{Code: CodeProviderUnavailable, Message: "识别服务请求失败", Retryable: retryable, HTTPStatus: response.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxProviderResponseBytes+1))
	if err != nil {
		return nil, &ProviderError{Code: CodeProviderUnavailable, Message: "识别服务响应读取失败", Retryable: true, Cause: err}
	}
	if len(body) > maxProviderResponseBytes {
		return nil, &ProviderError{Code: CodeInvalidProviderReply, Message: "识别服务返回无效结果", Retryable: false, Cause: ErrInvalidResponse}
	}
	var result completionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, &ProviderError{Code: CodeInvalidProviderReply, Message: "识别服务返回无效结果", Retryable: false, Cause: err}
	}
	return &result, nil
}

func decodeStructuredResult(content string) (*Result, error) {
	decoder := json.NewDecoder(bytes.NewReader([]byte(content)))
	decoder.DisallowUnknownFields()
	var response structuredResult
	if err := decoder.Decode(&response); err != nil {
		return nil, ErrInvalidResponse
	}
	var extra interface{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, ErrInvalidResponse
	}
	if response.Drafts == nil || len(*response.Drafts) > maxCandidates {
		return nil, ErrInvalidResponse
	}
	result := &Result{Candidates: make([]Candidate, 0, len(*response.Drafts))}
	for _, candidate := range *response.Drafts {
		validated, err := validateCandidate(candidate)
		if err != nil {
			return nil, ErrInvalidResponse
		}
		result.Candidates = append(result.Candidates, validated)
	}
	return result, nil
}

type chatCompletionRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	ResponseFormat responseFormat `json:"response_format"`
}

type chatMessage struct {
	Role    string        `json:"role"`
	Content []contentPart `json:"content"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type completionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type structuredResult struct {
	Drafts *[]rawCandidate `json:"drafts"`
}

const systemPrompt = `Return only one JSON object with a drafts array. Each draft must contain exactly kind, merchant, note, amountFen, occurredAt, confidenceBps, accountRef, categoryRef, and suggestedCategoryName. accountRef and categoryRef must be empty strings unless they exactly match refs supplied in the request context. Never return account or category public IDs, statement IDs, balances, available credit, full account numbers, or duplicate fields.

kind must be one of expense, income, transfer, repayment, or refund. Use expense for money paid for goods or services; income for salary or other new earnings; transfer when money moves between the user's own accounts; repayment when money is paid from one account to a credit card or loan, including notices saying a deposit/payment made a card bill paid off; and refund when a merchant or payment platform returns a previous expense. A refund is not income.

amountFen must be the positive transaction amount in fen. Never use account balance, available credit, remaining bill, credit limit, or points as amountFen. For repayment notices, use the deposit/payment/repayment amount, not the resulting balance or remaining amount. occurredAt must be an ISO 8601 timestamp with timezone. confidenceBps must be an integer from 0 through 10000. Choose categoryRef only from a compatible existing category: expense for expense or refund, income for income, and empty for transfer or repayment. suggestedCategoryName may be non-empty only for expense or refund when no supplied expense category fits; keep it short and reusable. If no actual transaction can be identified, return {"drafts":[]}. Do not add any other fields.`
