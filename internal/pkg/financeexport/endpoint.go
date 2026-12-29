package financeexport

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type Endpoints struct {
	Create        endpoint.Endpoint
	Get           endpoint.Endpoint
	DownloadToken endpoint.Endpoint
	Download      endpoint.Endpoint
}

type request struct {
	ExportID string
	Token    string
	Create   CreateRequest
}

func MakeEndpoints(service Service) Endpoints {
	return Endpoints{
		Create: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.Create(ctx, accountID, raw.(request).Create)
			return encode.Response{Data: result, Error: err}, nil
		},
		Get: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.Get(ctx, accountID, raw.(request).ExportID)
			return encode.Response{Data: result, Error: err}, nil
		},
		DownloadToken: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.GenerateDownloadToken(ctx, accountID, raw.(request).ExportID)
			return encode.Response{Data: result, Error: err}, nil
		},
		Download: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			value := raw.(request)
			result, err := service.Download(ctx, accountID, value.ExportID, value.Token)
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
