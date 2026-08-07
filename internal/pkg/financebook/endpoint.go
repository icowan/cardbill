package financebook

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type bookRequest struct {
	BookID string
	Create CreateRequest
}
type Endpoints struct{ List, Create, Get endpoint.Endpoint }

func account(ctx context.Context) (uint, error) {
	v, ok := financeauth.AccountID(ctx)
	if !ok {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")
	}
	return v, nil
}
func MakeEndpoints(s Service) Endpoints {
	return Endpoints{List: func(ctx context.Context, _ interface{}) (interface{}, error) {
		id, err := account(ctx)
		if err != nil {
			return encode.Response{Error: err}, nil
		}
		v, err := s.List(ctx, id)
		return encode.Response{Data: v, Error: err}, nil
	}, Create: func(ctx context.Context, r interface{}) (interface{}, error) {
		id, err := account(ctx)
		if err != nil {
			return encode.Response{Error: err}, nil
		}
		v, err := s.Create(ctx, id, r.(bookRequest).Create)
		return encode.Response{Data: v, Error: err}, nil
	}, Get: func(ctx context.Context, r interface{}) (interface{}, error) {
		id, err := account(ctx)
		if err != nil {
			return encode.Response{Error: err}, nil
		}
		v, err := s.Get(ctx, id, r.(bookRequest).BookID)
		return encode.Response{Data: v, Error: err}, nil
	}}
}
