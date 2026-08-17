package financerecognition

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func TestOpenAIProviderUsesOTelDefaultTransport(t *testing.T) {
	client := defaultHTTPClient(time.Second)
	require.Equal(t, time.Second, client.Timeout)
	require.IsType(t, &otelhttp.Transport{}, client.Transport)
}

func TestOpenAIProviderUsesConfiguredModelAndMultimodalParts(t *testing.T) {
	var received chatCompletionRequest
	server := newRecognitionTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/chat/completions", r.URL.Path)
		require.Equal(t, "Bearer test-secret", r.Header.Get("Authorization"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&received))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"drafts\":[{\"kind\":\"expense\",\"merchant\":\"咖啡店\",\"note\":\"早餐\",\"amountFen\":1250,\"occurredAt\":\"2026-08-05T09:30:00+08:00\",\"confidenceBps\":8750,\"accountRef\":\"account_1\",\"categoryRef\":\"category_1\",\"suggestedCategoryName\":\"\"}]}"}}]}`))
	}))
	defer server.Close()

	provider, err := NewOpenAIProvider(Config{Enabled: true, BaseURL: server.URL, APIKey: "test-secret", Model: "configured-model", Timeout: time.Second})
	require.NoError(t, err)
	result, err := provider.Recognize(context.Background(), Input{
		MIMEType: "image/png", Data: minimalPNG(t),
		References: ReferenceContext{
			Accounts:   []AccountReference{{Ref: "account_1", Name: "微信支付", Institution: "腾讯", Type: "wallet", LastFour: "1234", Aliases: []string{"零钱"}}},
			Categories: []CategoryReference{{Ref: "category_1", Name: "餐饮", Kind: "expense"}},
		},
	})
	require.NoError(t, err)
	require.Len(t, result.Candidates, 1)
	require.Equal(t, "expense", result.Candidates[0].Kind)
	require.Equal(t, int64(1250), result.Candidates[0].AmountFen)
	require.Equal(t, "account_1", result.Candidates[0].AccountRef)
	require.Equal(t, "category_1", result.Candidates[0].CategoryRef)
	require.Equal(t, "configured-model", received.Model)
	require.Equal(t, "json_object", received.ResponseFormat.Type)
	require.Len(t, received.Messages, 2)
	require.Contains(t, received.Messages[0].Content[0].Text, "refund")
	require.Contains(t, received.Messages[0].Content[0].Text, "Never return account")
	require.Contains(t, received.Messages[0].Content[0].Text, "deposit/payment/repayment amount")
	require.Len(t, received.Messages[1].Content, 2)
	require.Equal(t, "text", received.Messages[1].Content[0].Type)
	require.Contains(t, received.Messages[1].Content[0].Text, `"lastFour":"1234"`)
	require.Contains(t, received.Messages[1].Content[0].Text, `"aliases":["零钱"]`)
	require.NotContains(t, received.Messages[1].Content[0].Text, "balance")
	require.NotContains(t, received.Messages[1].Content[0].Text, "publicId")
	require.Equal(t, "image_url", received.Messages[1].Content[1].Type)
	require.NotEmpty(t, received.Messages[1].Content[1].ImageURL.URL)

	_, err = provider.Recognize(context.Background(), Input{MIMEType: "application/pdf", DataURL: "data:application/pdf;base64,JVBERi0x"})
	require.NoError(t, err)
	require.Equal(t, "file", received.Messages[1].Content[0].Type)
	require.Equal(t, "document.pdf", received.Messages[1].Content[0].File.Filename)
}

func TestOpenAIProviderHonorsTimeoutWithoutReturningResponseBody(t *testing.T) {
	cancelled := make(chan struct{})
	provider, err := NewOpenAIProvider(Config{Enabled: true, BaseURL: "http://provider.invalid", APIKey: "secret-value", Model: "configured-model", Timeout: 20 * time.Millisecond}, kithttp.SetClient(&http.Client{Transport: cancelTrackingTransport{cancelled: cancelled}}))
	require.NoError(t, err)
	startedAt := time.Now()
	_, err = provider.Recognize(context.Background(), Input{Text: "支付通知"})
	require.Less(t, time.Since(startedAt), 500*time.Millisecond)
	require.Eventually(t, func() bool {
		select {
		case <-cancelled:
			return true
		default:
			return false
		}
	}, 500*time.Millisecond, time.Millisecond)
	var providerErr *ProviderError
	require.ErrorAs(t, err, &providerErr)
	require.Equal(t, CodeProviderTimeout, providerErr.Code)
	require.NotContains(t, providerErr.Error(), "secret-value")
}

type cancelTrackingTransport struct {
	cancelled chan struct{}
}

func (t cancelTrackingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	<-request.Context().Done()
	close(t.cancelled)
	return nil, request.Context().Err()
}

func TestRecognitionReferenceAndCandidateLimitsCountChineseCharacters(t *testing.T) {
	_, err := referenceContextPart(ReferenceContext{
		Accounts:   []AccountReference{{Ref: "account_1", Name: strings.Repeat("账户", 64), Institution: strings.Repeat("银", 128), Type: "debit", LastFour: "1234", Aliases: []string{strings.Repeat("别", 32)}}},
		Categories: []CategoryReference{{Ref: "category_1", Name: strings.Repeat("类", 64), Kind: "expense"}},
	})
	require.NoError(t, err)

	_, err = validateCandidate(rawCandidate{Kind: "expense", Merchant: strings.Repeat("商", 128), Note: strings.Repeat("注", 512), AmountFen: 100, OccurredAt: "2026-08-05T09:30:00Z", ConfidenceBPS: 9000, AccountRef: "account_1", CategoryRef: "category_1", SuggestedCategoryName: strings.Repeat("类", 64)})
	require.NoError(t, err)

	_, err = validateCandidate(rawCandidate{Kind: "expense", Merchant: strings.Repeat("商", 129), AmountFen: 100, OccurredAt: "2026-08-05T09:30:00Z", ConfidenceBPS: 9000})
	require.ErrorIs(t, err, ErrInvalidResponse)
}

func TestOpenAIProviderRejectsInvalidStructuredJSONAndFields(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "not json", content: "not-json"},
		{name: "unknown field", content: `{"drafts":[{"kind":"expense","merchant":"shop","note":"","amountFen":100,"occurredAt":"2026-08-05T09:30:00Z","confidenceBps":9000,"unexpected":true}]}`},
		{name: "invalid kind", content: `{"drafts":[{"kind":"balance","merchant":"shop","note":"","amountFen":100,"occurredAt":"2026-08-05T09:30:00Z","confidenceBps":9000}]}`},
		{name: "non-positive amount", content: `{"drafts":[{"kind":"expense","merchant":"shop","note":"","amountFen":0,"occurredAt":"2026-08-05T09:30:00Z","confidenceBps":9000}]}`},
		{name: "invalid time", content: `{"drafts":[{"kind":"expense","merchant":"shop","note":"","amountFen":100,"occurredAt":"2026-08-05","confidenceBps":9000}]}`},
		{name: "confidence out of range", content: `{"drafts":[{"kind":"expense","merchant":"shop","note":"","amountFen":100,"occurredAt":"2026-08-05T09:30:00Z","confidenceBps":10001}]}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newRecognitionTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				response := map[string]interface{}{"choices": []interface{}{map[string]interface{}{"message": map[string]string{"content": test.content}}}}
				w.Header().Set("Content-Type", "application/json")
				require.NoError(t, json.NewEncoder(w).Encode(response))
			}))
			defer server.Close()
			provider, err := NewOpenAIProvider(Config{Enabled: true, BaseURL: server.URL, APIKey: "secret", Model: "configured-model", Timeout: time.Second})
			require.NoError(t, err)
			_, err = provider.Recognize(context.Background(), Input{Text: strings.Repeat("x", 3)})
			var providerErr *ProviderError
			require.ErrorAs(t, err, &providerErr)
			require.Equal(t, CodeInvalidProviderReply, providerErr.Code)
			require.True(t, errors.Is(err, ErrInvalidResponse))
		})
	}
}

func TestDecodeStructuredResultSupportsAllTransactionKinds(t *testing.T) {
	content := `{"drafts":[` +
		`{"kind":"expense","merchant":"午餐","note":"","amountFen":1200,"occurredAt":"2026-08-05T09:30:00+08:00","confidenceBps":9000},` +
		`{"kind":"income","merchant":"工资","note":"","amountFen":800000,"occurredAt":"2026-08-05T09:30:00+08:00","confidenceBps":9000},` +
		`{"kind":"transfer","merchant":"账户转账","note":"","amountFen":50000,"occurredAt":"2026-08-05T09:30:00+08:00","confidenceBps":9000},` +
		`{"kind":"repayment","merchant":"信用卡还款","note":"账单已还清","amountFen":699061,"occurredAt":"2026-08-05T09:30:00+08:00","confidenceBps":9000},` +
		`{"kind":"refund","merchant":"商户退款","note":"","amountFen":3200,"occurredAt":"2026-08-05T09:30:00+08:00","confidenceBps":9000}]}`
	result, err := decodeStructuredResult(content)
	require.NoError(t, err)
	require.Len(t, result.Candidates, 5)
	require.Equal(t, []string{"expense", "income", "transfer", "repayment", "refund"}, []string{result.Candidates[0].Kind, result.Candidates[1].Kind, result.Candidates[2].Kind, result.Candidates[3].Kind, result.Candidates[4].Kind})
	require.Equal(t, int64(699061), result.Candidates[3].AmountFen)
}

func TestDecodeStructuredResultAllowsNoCandidates(t *testing.T) {
	result, err := decodeStructuredResult(`{"drafts":[]}`)
	require.NoError(t, err)
	require.Empty(t, result.Candidates)
}

func newRecognitionTestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	server := httptest.NewUnstartedServer(handler)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	server.Listener = listener
	server.Start()
	return server
}

func minimalPNG(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	require.NoError(t, err)
	return data
}

func TestOpenAIProviderRequiresConfigurationWhenEnabled(t *testing.T) {
	_, err := NewOpenAIProvider(Config{Enabled: true, Timeout: time.Second})
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrFeatureUnavailable)
	_, err = NewOpenAIProvider(Config{Enabled: false})
	require.ErrorIs(t, err, ErrFeatureUnavailable)
}
