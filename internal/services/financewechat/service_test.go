package financewechat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSendSubscribeMessageCachesAccessToken(t *testing.T) {
	var tokenCalls atomic.Int32
	var sendCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/cgi-bin/token":
			tokenCalls.Add(1)
			require.Equal(t, "client_1", request.URL.Query().Get("appid"))
			_, _ = writer.Write([]byte(`{"access_token":"token-1","expires_in":7200}`))
		case "/cgi-bin/message/subscribe/send":
			sendCalls.Add(1)
			require.Equal(t, "token-1", request.URL.Query().Get("access_token"))
			var payload sendRequest
			require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
			require.Equal(t, "openid-1", payload.Touser)
			require.Equal(t, "template-1", payload.TemplateID)
			_, _ = writer.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	service, err := New(server.URL, "client_1", "secret_1", time.Second)
	require.NoError(t, err)
	request := SendRequest{OpenID: "openid-1", TemplateID: "template-1", Page: "/pages/today/index", MiniProgramState: "formal", Data: map[string]TemplateValue{"thing1": {Value: "明账周报提醒"}}}
	require.NoError(t, service.SendSubscribeMessage(context.Background(), request))
	require.NoError(t, service.SendSubscribeMessage(context.Background(), request))
	require.Equal(t, int32(1), tokenCalls.Load())
	require.Equal(t, int32(2), sendCalls.Load())
}
