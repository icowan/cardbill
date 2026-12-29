package financenotification

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type bookRequest struct {
	BookID        string
	Preferences   PreferencesRequest
	Authorization AuthorizeRequest
}

type Endpoints struct{ Get, Update, Authorize endpoint.Endpoint }

func MakeEndpoints(service Service) Endpoints {
	return Endpoints{
		Get: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.Get(ctx, id, request.(bookRequest).BookID)
			return encode.Response{Data: result, Error: err}, nil
		},
		Update: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			v := request.(bookRequest)
			result, err := service.Update(ctx, id, v.BookID, v.Preferences)
			return encode.Response{Data: result, Error: err}, nil
		},
		Authorize: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.Authorize(ctx, id, request.(bookRequest).Authorization)
			return encode.Response{Data: result, Error: err}, nil
		},
	}
}

func account(ctx context.Context) (uint, error) {
	id, ok := financeauth.AccountID(ctx)
	if !ok {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")
	}
	return id, nil
}
