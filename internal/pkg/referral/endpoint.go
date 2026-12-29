package referral

import (
	"context"
	"strconv"

	"github.com/go-kit/kit/endpoint"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/middleware"
)

// Endpoints 端点集合
type Endpoints struct {
	GetOrCreateCodeEndpoint      endpoint.Endpoint
	GetStatsEndpoint             endpoint.Endpoint
	GetReferralListEndpoint      endpoint.Endpoint
	GetWechatShareConfigEndpoint endpoint.Endpoint
	GetQRCodeEndpoint            endpoint.Endpoint
}

// MakeEndpoints 创建端点
func MakeEndpoints(s Service, mdw map[string][]endpoint.Middleware) Endpoints {
	eps := Endpoints{
		GetOrCreateCodeEndpoint:      makeGetOrCreateCodeEndpoint(s),
		GetStatsEndpoint:             makeGetStatsEndpoint(s),
		GetReferralListEndpoint:      makeGetReferralListEndpoint(s),
		GetWechatShareConfigEndpoint: makeGetWechatShareConfigEndpoint(s),
		GetQRCodeEndpoint:            makeGetQRCodeEndpoint(s),
	}

	for _, m := range mdw["Referral"] {
		eps.GetOrCreateCodeEndpoint = m(eps.GetOrCreateCodeEndpoint)
		eps.GetStatsEndpoint = m(eps.GetStatsEndpoint)
		eps.GetReferralListEndpoint = m(eps.GetReferralListEndpoint)
		eps.GetWechatShareConfigEndpoint = m(eps.GetWechatShareConfigEndpoint)
		eps.GetQRCodeEndpoint = m(eps.GetQRCodeEndpoint)
	}

	return eps
}

func makeGetOrCreateCodeEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		accountId, ok := middleware.GetAccountId(ctx)
		if !ok {
			return nil, encode.ErrAuthNotLogin.Error()
		}
		res, err := s.GetOrCreateCode(ctx, accountId)
		return encode.Response{
			Success: true,
			Code:    200,
			Data:    res,
		}, err
	}
}

func makeGetStatsEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		accountId, ok := middleware.GetAccountId(ctx)
		if !ok {
			return nil, encode.ErrAuthNotLogin.Error()
		}
		res, err := s.GetStats(ctx, accountId)
		return encode.Response{
			Success: true,
			Code:    200,
			Data:    res,
		}, err
	}
}

func makeGetReferralListEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		accountId, ok := middleware.GetAccountId(ctx)
		if !ok {
			return nil, encode.ErrAuthNotLogin.Error()
		}
		req := request.(ListRequest)
		res, err := s.GetReferralList(ctx, accountId, req)
		return encode.Response{
			Success: true,
			Code:    200,
			Data:    res,
		}, err
	}
}

func makeGetWechatShareConfigEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		accountId, ok := middleware.GetAccountId(ctx)
		if !ok {
			return nil, encode.ErrAuthNotLogin.Error()
		}
		req := request.(ShareConfigRequest)
		res, err := s.GetWechatShareConfig(ctx, accountId, req)
		return encode.Response{
			Success: true,
			Code:    200,
			Data:    res,
		}, err
	}
}

func makeGetQRCodeEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		accountId, ok := middleware.GetAccountId(ctx)
		if !ok {
			return nil, encode.ErrAuthNotLogin.Error()
		}
		req := request.(QRCodeRequest)
		res, err := s.GetQRCode(ctx, accountId, req)
		return encode.Response{
			Success: true,
			Code:    200,
			Data:    res,
		}, err
	}
}

// parseIntDefault 从字符串解析整数，失败返回默认值
func parseIntDefault(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}
