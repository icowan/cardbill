package financetimeline

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type request struct {
	BookID string
	Month  string
	From   string
	To     string
	Types  []string
}

type Endpoints struct {
	Calendar endpoint.Endpoint
	Timeline endpoint.Endpoint
}

func MakeEndpoints(s Service) Endpoints {
	wrap := func(fn func(context.Context, uint, request) (interface{}, error)) endpoint.Endpoint {
		return func(ctx context.Context, value interface{}) (interface{}, error) {
			accountID, ok := financeauth.AccountID(ctx)
			if !ok {
				return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
			}
			data, err := fn(ctx, accountID, value.(request))
			return encode.Response{Data: data, Error: err}, nil
		}
	}
	return Endpoints{
		Calendar: wrap(func(ctx context.Context, accountID uint, value request) (interface{}, error) {
			return s.Calendar(ctx, accountID, value.BookID, value.Month)
		}),
		Timeline: wrap(func(ctx context.Context, accountID uint, value request) (interface{}, error) {
			return s.Timeline(ctx, accountID, value.BookID, value.From, value.To, value.Types)
		}),
	}
}
