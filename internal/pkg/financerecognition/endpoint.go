package financerecognition

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type request struct {
	BookID  string
	JobID   string
	DraftID string
	Create  CreateInput
	List    ListJobsRequest
	Patch   DraftPatchRequest
	Confirm ConfirmRequest
}

type Endpoints struct {
	CreateJob   endpoint.Endpoint
	ListJobs    endpoint.Endpoint
	GetJob      endpoint.Endpoint
	CancelJob   endpoint.Endpoint
	UpdateDraft endpoint.Endpoint
	Confirm     endpoint.Endpoint
}

func MakeEndpoints(service Service) Endpoints {
	account := func(ctx context.Context) (uint, error) {
		accountID, ok := financeauth.AccountID(ctx)
		if !ok {
			return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")
		}
		return accountID, nil
	}
	return Endpoints{
		CreateJob: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			value := raw.(request)
			result, err := service.CreateJob(ctx, accountID, value.BookID, value.Create)
			return encode.Response{Data: result, Error: err}, nil
		},
		ListJobs: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			value := raw.(request)
			result, err := service.ListJobs(ctx, accountID, value.BookID, value.List)
			return encode.Response{Data: result, Error: err}, nil
		},
		GetJob: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			value := raw.(request)
			result, err := service.GetJob(ctx, accountID, value.BookID, value.JobID)
			return encode.Response{Data: result, Error: err}, nil
		},
		CancelJob: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			value := raw.(request)
			result, err := service.CancelJob(ctx, accountID, value.BookID, value.JobID)
			return encode.Response{Data: result, Error: err}, nil
		},
		UpdateDraft: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			value := raw.(request)
			result, err := service.UpdateDraft(ctx, accountID, value.BookID, value.JobID, value.DraftID, value.Patch)
			return encode.Response{Data: result, Error: err}, nil
		},
		Confirm: func(ctx context.Context, raw interface{}) (interface{}, error) {
			accountID, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			value := raw.(request)
			result, err := service.Confirm(ctx, accountID, value.BookID, value.JobID, value.Confirm)
			return encode.Response{Data: result, Error: err}, nil
		},
	}
}
