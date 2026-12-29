package wechatllm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/pkg/wechatcallback"
	"github.com/icowan/cardbill/internal/repository/types"
)

func TestProcessSendsTextAndConfiguredProviderValues(t *testing.T) {
	var request chatCompletionRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/chat/completions", r.URL.Path)
		require.Equal(t, "Bearer test-secret", r.Header.Get("Authorization"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"收到"}}]}`))
	}))
	defer server.Close()

	handler, err := New(
		WithBaseURL(server.URL),
		WithAPIKey("test-secret"),
		WithModelName("wechat-model"),
		WithTimeout(time.Second),
	)
	require.NoError(t, err)

	response, err := handler.Process(context.Background(), "open-id", &wechatcallback.LLMInput{
		MsgType: "text",
		Content: "你好",
	})
	require.NoError(t, err)
	require.Contains(t, response, "收到")
	require.Equal(t, "wechat-model", request.Model)
	require.Len(t, request.Messages, 2)
	require.Equal(t, "你好", request.Messages[1].Content)
	require.Equal(t, defaultTemp, request.Temperature)
	require.Equal(t, defaultMaxTokens, request.MaxTokens)
}

func TestProcessPreservesVoiceRecognitionAndCurrentImageMultimodalInput(t *testing.T) {
	var requests []chatCompletionRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request chatCompletionRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		requests = append(requests, request)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"好的"}}]}`))
	}))
	defer server.Close()

	handler, err := New(
		WithBaseURL(server.URL),
		WithAPIKey("secret"),
		WithModelName("model"),
		WithTimeout(time.Second),
	)
	require.NoError(t, err)
	_, err = handler.Process(context.Background(), "open-id", &wechatcallback.LLMInput{
		MsgType: "voice",
		Content: "语音识别文本",
	})
	require.NoError(t, err)
	_, err = handler.Process(context.Background(), "open-id", &wechatcallback.LLMInput{
		MsgType: "image",
		PicUrl:  "https://wechat.example/image.jpg",
	})
	require.NoError(t, err)

	require.Len(t, requests, 2)
	require.Equal(t, "语音识别文本", requests[0].Messages[1].Content)
	imageParts, ok := requests[1].Messages[1].Content.([]interface{})
	require.True(t, ok)
	require.Len(t, imageParts, 1)
	imagePart, ok := imageParts[0].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "image_url", imagePart["type"])
	imageURL, ok := imagePart["image_url"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "https://wechat.example/image.jpg", imageURL["url"])
}

func TestBuildMessagesUsesHistoricalImageMarkerOnly(t *testing.T) {
	history := []*types.WechatMessage{
		{MsgType: types.WechatMsgTypeImage, PicUrl: "https://old.example/image.jpg", LLMResponse: "旧回复"},
		{MsgType: types.WechatMsgTypeVoice, Recognition: "旧语音", LLMResponse: "语音回复"},
	}
	messages := buildMessages("system", history, types.WechatMsgTypeText, "当前问题", "")
	require.Len(t, messages, 6)
	require.Equal(t, historicalImageMarker, messages[1].Content)
	require.Equal(t, "旧回复", messages[2].Content)
	require.Equal(t, "旧语音", messages[3].Content)
	require.Equal(t, "语音回复", messages[4].Content)
	require.Equal(t, "当前问题", messages[5].Content)
}

func TestNewRejectsIncompleteOrOutOfRangeConfiguration(t *testing.T) {
	_, err := New(WithAPIKey("secret"), WithModelName("model"))
	require.Error(t, err)

	_, err = New(WithBaseURL("http://provider.example"), WithAPIKey("secret"), WithModelName("model"), WithTimeout(0))
	require.Error(t, err)
	_, err = New(WithBaseURL("http://provider.example"), WithAPIKey("secret"), WithModelName("model"), WithTimeout(4001*time.Millisecond))
	require.Error(t, err)

	_, err = New(WithBaseURL("http://provider.example?api_key=secret"), WithAPIKey("secret"), WithModelName("model"))
	require.Error(t, err)
}

func TestProcessRejectsProviderFailuresWithoutResponseBody(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
	}{
		{name: "rate limited", statusCode: http.StatusTooManyRequests, body: `{"error":"secret-request-body"}`},
		{name: "server error", statusCode: http.StatusInternalServerError, body: `{"error":"secret-request-body"}`},
		{name: "invalid json", statusCode: http.StatusOK, body: "not-json"},
		{name: "empty choices", statusCode: http.StatusOK, body: `{"choices":[]}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.statusCode)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			handler, err := New(WithBaseURL(server.URL), WithAPIKey("secret-key"), WithModelName("model"))
			require.NoError(t, err)
			_, err = handler.Process(context.Background(), "open-id", &wechatcallback.LLMInput{MsgType: "text", Content: "消息"})
			require.Error(t, err)
			require.NotContains(t, err.Error(), "secret-key")
			require.NotContains(t, err.Error(), "secret-request-body")
		})
	}
}

func TestProcessRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"` + strings.Repeat("x", maxProviderResponseBytes) + `"}}]}`))
	}))
	defer server.Close()
	handler, err := New(WithBaseURL(server.URL), WithAPIKey("secret"), WithModelName("model"))
	require.NoError(t, err)
	_, err = handler.Process(context.Background(), "open-id", &wechatcallback.LLMInput{MsgType: "text", Content: "消息"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "1 MiB")
}

func TestProcessHonorsTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"迟到"}}]}`))
	}))
	defer server.Close()
	handler, err := New(
		WithBaseURL(server.URL),
		WithAPIKey("secret"),
		WithModelName("model"),
		WithTimeout(10*time.Millisecond),
	)
	require.NoError(t, err)
	_, err = handler.Process(context.Background(), "open-id", &wechatcallback.LLMInput{MsgType: "text", Content: "消息"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "timed out")
}
