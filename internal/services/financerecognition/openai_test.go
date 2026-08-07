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
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"drafts\":[{\"merchant\":\"咖啡店\",\"note\":\"早餐\",\"amountFen\":1250,\"occurredAt\":\"2026-08-05T09:30:00+08:00\",\"accountPublicId\":\"account-1\",\"categoryPublicId\":\"category-1\",\"confidenceBps\":8750,\"duplicateOf\":null}]}"}}]}`))
	}))
	defer server.Close()

	provider, err := NewOpenAIProvider(Config{Enabled: true, BaseURL: server.URL, APIKey: "test-secret", Model: "configured-model", Timeout: time.Second})
	require.NoError(t, err)
	result, err := provider.Recognize(context.Background(), Input{MIMEType: "image/png", Data: minimalPNG(t)})
	require.NoError(t, err)
	require.Len(t, result.Candidates, 1)
	require.Equal(t, int64(1250), result.Candidates[0].AmountFen)
	require.Equal(t, "configured-model", received.Model)
	require.Equal(t, "json_object", received.ResponseFormat.Type)
	require.Len(t, received.Messages, 2)
	require.Contains(t, received.Messages[0].Content[0].Text, "empty string")
	require.Contains(t, received.Messages[0].Content[0].Text, "never invent a UUID")
	require.Equal(t, "image_url", received.Messages[1].Content[0].Type)
	require.NotEmpty(t, received.Messages[1].Content[0].ImageURL.URL)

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

func TestOpenAIProviderRejectsInvalidStructuredJSONAndFields(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "not json", content: "not-json"},
		{name: "unknown field", content: `{"drafts":[{"merchant":"shop","amountFen":100,"occurredAt":"2026-08-05T09:30:00Z","confidenceBps":9000,"unexpected":true}]}`},
		{name: "non-positive amount", content: `{"drafts":[{"merchant":"shop","amountFen":0,"occurredAt":"2026-08-05T09:30:00Z","confidenceBps":9000}]}`},
		{name: "invalid time", content: `{"drafts":[{"merchant":"shop","amountFen":100,"occurredAt":"2026-08-05","confidenceBps":9000}]}`},
		{name: "confidence out of range", content: `{"drafts":[{"merchant":"shop","amountFen":100,"occurredAt":"2026-08-05T09:30:00Z","confidenceBps":10001}]}`},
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
