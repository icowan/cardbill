package wechatcallback

import (
	"context"
	"io"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

// MakeHTTPHandler 创建 HTTP 处理器
func MakeHTTPHandler(s Service, eps Endpoints, opts []kithttp.ServerOption) http.Handler {
	r := mux.NewRouter()

	// 使用 PowerWeChat SDK 的 ServeHTTP 处理回调（推荐）
	// GET + POST /callback - 由 PowerWeChat SDK 统一处理
	r.Handle("/callback", kithttp.NewServer(
		eps.ServeHTTPEndpoint,
		decodeServeHTTPRequest,
		encodeServeHTTPResponse,
		opts...,
	)).Methods(http.MethodGet, http.MethodPost)

	return r
}

// MakeEndpointsMiddleware 创建端点中间件
func MakeEndpointsMiddleware(mdw ...endpoint.Middleware) map[string][]endpoint.Middleware {
	return map[string][]endpoint.Middleware{
		"WechatCallback": mdw,
	}
}

// decodeServeHTTPRequest 解码 ServeHTTP 请求（直接传递 http.Request）
func decodeServeHTTPRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return ServeHTTPRequest{
		Request: r,
	}, nil
}

// encodeServeHTTPResponse 编码 ServeHTTP 响应（从 PowerWeChat 返回的 http.Response 中提取内容）
func encodeServeHTTPResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	resp := response.(*http.Response)
	if resp == nil {
		// 无响应时返回 success
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, err := w.Write([]byte("success"))
		return err
	}

	// 复制响应头
	for k, v := range resp.Header {
		for _, vv := range v {
			w.Header().Add(k, vv)
		}
	}
	if resp.StatusCode > 0 {
		w.WriteHeader(resp.StatusCode)
	}

	// 复制响应体
	if resp.Body != nil {
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		_, err = w.Write(body)
		return err
	}

	return nil
}

// decodeVerifyServerRequest 解码服务器验证请求（保留兼容）
func decodeVerifyServerRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return ServerVerifyRequest{
		Signature: r.URL.Query().Get("signature"),
		Timestamp: r.URL.Query().Get("timestamp"),
		Nonce:     r.URL.Query().Get("nonce"),
		Echostr:   r.URL.Query().Get("echostr"),
	}, nil
}

// encodeVerifyServerResponse 编码服务器验证响应（保留兼容）
func encodeVerifyServerResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	resp := response.(string)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err := w.Write([]byte(resp))
	return err
}

// decodeHandleMessageRequest 解码消息推送请求（保留兼容）
func decodeHandleMessageRequest(_ context.Context, r *http.Request) (interface{}, error) {
	// 读取请求体
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	return MessagePushRequest{
		Signature:    r.URL.Query().Get("signature"),
		Timestamp:    r.URL.Query().Get("timestamp"),
		Nonce:        r.URL.Query().Get("nonce"),
		OpenId:       r.URL.Query().Get("openid"),
		EncryptType:  r.URL.Query().Get("encrypt_type"),
		MsgSignature: r.URL.Query().Get("msg_signature"),
		RawBody:      body,
	}, nil
}

// encodeHandleMessageResponse 编码消息处理响应（保留兼容）
func encodeHandleMessageResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	resp := response.(*HandleMessageResponse)

	if resp.ReplyXML != "" {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_, err := w.Write([]byte(resp.ReplyXML))
		return err
	}

	// 无需回复时返回 success
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err := w.Write([]byte("success"))
	return err
}
