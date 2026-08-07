package wechatcallback

import (
	"context"
	"encoding/xml"
	"net/http"

	"github.com/go-kit/kit/endpoint"
)

// Endpoints 端点集合
type Endpoints struct {
	VerifyServerEndpoint  endpoint.Endpoint
	HandleMessageEndpoint endpoint.Endpoint
	ServeHTTPEndpoint     endpoint.Endpoint
}

// ServeHTTPRequest 包装 HTTP 请求
type ServeHTTPRequest struct {
	Request *http.Request
}

// MakeEndpoints 创建端点集合
func MakeEndpoints(s Service, mdw map[string][]endpoint.Middleware) Endpoints {
	eps := Endpoints{
		VerifyServerEndpoint:  makeVerifyServerEndpoint(s),
		HandleMessageEndpoint: makeHandleMessageEndpoint(s),
		ServeHTTPEndpoint:     makeServeHTTPEndpoint(s),
	}

	// 应用中间件
	for _, m := range mdw["WechatCallback"] {
		eps.VerifyServerEndpoint = m(eps.VerifyServerEndpoint)
		eps.HandleMessageEndpoint = m(eps.HandleMessageEndpoint)
		eps.ServeHTTPEndpoint = m(eps.ServeHTTPEndpoint)
	}

	return eps
}

func makeVerifyServerEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(ServerVerifyRequest)
		return s.VerifyServer(ctx, req)
	}
}

func makeHandleMessageEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(MessagePushRequest)

		// 解析 XML
		var msg WechatMessage
		if err := xml.Unmarshal(req.RawBody, &msg); err != nil {
			return nil, err
		}

		return s.HandleMessage(ctx, req.OpenId, &msg, string(req.RawBody))
	}
}

func makeServeHTTPEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(ServeHTTPRequest)
		return s.ServeHTTP(ctx, req.Request)
	}
}
