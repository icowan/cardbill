package financeimport

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	service "github.com/icowan/cardbill/internal/services/financeimport"
)

type requestEnvelope struct {
	BookID  string
	JobID   string
	Create  service.CreateRequest
	Mapping service.MappingRequest
	Confirm service.ConfirmRequest
}

type Endpoints struct {
	Create        endpoint.Endpoint
	GetJob        endpoint.Endpoint
	Preview       endpoint.Endpoint
	UpdateMapping endpoint.Endpoint
	Confirm       endpoint.Endpoint
	Cancel        endpoint.Endpoint
}

func MakeEndpoints(s service.Service) Endpoints {
	wrap := func(fn func(context.Context, uint, requestEnvelope) (interface{}, error)) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (interface{}, error) {
			accountID, ok := financeauth.AccountID(ctx)
			if !ok {
				return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
			}
			value, ok := request.(requestEnvelope)
			if !ok {
				return encode.Response{Error: encode.NewFinanceError(encode.FinanceValidation, "导入请求无效")}, nil
			}
			data, err := fn(ctx, accountID, value)
			return encode.Response{Data: data, Error: mapError(err)}, nil
		}
	}
	return Endpoints{
		Create: wrap(func(ctx context.Context, accountID uint, request requestEnvelope) (interface{}, error) {
			return s.Create(ctx, accountID, request.BookID, request.Create)
		}),
		GetJob: wrap(func(ctx context.Context, accountID uint, request requestEnvelope) (interface{}, error) {
			return s.GetJob(ctx, accountID, request.BookID, request.JobID)
		}),
		Preview: wrap(func(ctx context.Context, accountID uint, request requestEnvelope) (interface{}, error) {
			return s.Preview(ctx, accountID, request.BookID, request.JobID)
		}),
		UpdateMapping: wrap(func(ctx context.Context, accountID uint, request requestEnvelope) (interface{}, error) {
			return s.UpdateMapping(ctx, accountID, request.BookID, request.JobID, request.Mapping)
		}),
		Confirm: wrap(func(ctx context.Context, accountID uint, request requestEnvelope) (interface{}, error) {
			return s.Confirm(ctx, accountID, request.BookID, request.JobID, request.Confirm)
		}),
		Cancel: wrap(func(ctx context.Context, accountID uint, request requestEnvelope) (interface{}, error) {
			return struct{}{}, s.Cancel(ctx, accountID, request.BookID, request.JobID)
		}),
	}
}
