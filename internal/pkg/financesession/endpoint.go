package financesession

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type Endpoints struct{ Login, Refresh, Logout, Get, UpdateProfile, UpdatePrivacyConsent endpoint.Endpoint }

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{Login: func(ctx context.Context, request interface{}) (interface{}, error) {
		res, err := s.Login(ctx, request.(LoginRequest))
		return encode.Response{Data: res, Error: err}, nil
	}, Refresh: func(ctx context.Context, request interface{}) (interface{}, error) {
		res, err := s.Refresh(ctx, request.(RefreshRequest))
		return encode.Response{Data: res, Error: err}, nil
	}, Logout: func(ctx context.Context, request interface{}) (interface{}, error) {
		id, ok := financeauth.AccountID(ctx)
		if !ok {
			return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
		}
		err := s.Logout(ctx, id, request.(LogoutRequest))
		return encode.Response{Data: struct{}{}, Error: err}, nil
	}, Get: func(ctx context.Context, _ interface{}) (interface{}, error) {
		id, ok := financeauth.AccountID(ctx)
		if !ok {
			return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
		}
		res, err := s.Get(ctx, id)
		return encode.Response{Data: res, Error: err}, nil
	}, UpdateProfile: func(ctx context.Context, request interface{}) (interface{}, error) {
		id, ok := financeauth.AccountID(ctx)
		if !ok {
			return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
		}
		res, err := s.UpdateProfile(ctx, id, request.(ProfileRequest))
		return encode.Response{Data: res, Error: err}, nil
	}, UpdatePrivacyConsent: func(ctx context.Context, request interface{}) (interface{}, error) {
		id, ok := financeauth.AccountID(ctx)
		if !ok {
			return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
		}
		res, err := s.UpdatePrivacyConsent(ctx, id, request.(PrivacyConsent))
		return encode.Response{Data: res, Error: err}, nil
	}}
}
