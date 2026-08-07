package financeonboarding

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type completeRequest struct {
	Key      string
	BodyHash string
	Payload  CompleteRequest
}

type Endpoints struct{ Complete endpoint.Endpoint }

func MakeEndpoints(service Service) Endpoints {
	return Endpoints{Complete: func(ctx context.Context, request interface{}) (interface{}, error) {
		accountID, ok := financeauth.AccountID(ctx)
		if !ok {
			return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
		}
		req := request.(completeRequest)
		result, err := service.Complete(ctx, accountID, req.Key, req.BodyHash, req.Payload)
		return encode.Response{Data: result, Error: err}, nil
	}}
}
