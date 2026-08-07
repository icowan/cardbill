package financeprivacy

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type Endpoints struct {
	Get    endpoint.Endpoint
	Update endpoint.Endpoint
}

func MakeEndpoints(service Service) Endpoints {
	return Endpoints{
		Get: func(ctx context.Context, _ interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.Get(ctx, accountID)
			return encode.Response{Data: result, Error: err}, nil
		},
		Update: func(ctx context.Context, request interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.Update(ctx, accountID, request.(UpdateRequest))
			return encode.Response{Data: result, Error: err}, nil
		},
	}
}

func account(ctx context.Context) (uint, error) {
	accountID, ok := financeauth.AccountID(ctx)
	if !ok {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")
	}
	return accountID, nil
}
