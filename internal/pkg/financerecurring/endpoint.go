package financerecurring

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type request struct {
	BookID        string
	RuleID        string
	OccurrenceID  string
	Status        string
	MerchantRule  MerchantRuleRequest
	RecurringRule RecurringRuleRequest
}

type Endpoints struct {
	ListMerchantRules, CreateMerchantRule, GetMerchantRule, UpdateMerchantRule, DeleteMerchantRule      endpoint.Endpoint
	ListRecurringRules, CreateRecurringRule, GetRecurringRule, UpdateRecurringRule, DeleteRecurringRule endpoint.Endpoint
	ListOccurrences, GetOccurrence, ConfirmOccurrence, SkipOccurrence                                   endpoint.Endpoint
}

func accountID(ctx context.Context) (uint, error) {
	id, ok := financeauth.AccountID(ctx)
	if !ok {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")
	}
	return id, nil
}

func response(ctx context.Context, value interface{}, err error) (interface{}, error) {
	return encode.Response{Data: value, Error: err}, nil
}

// MakeEndpoints constructs explicit-account endpoints for recurring APIs.
func MakeEndpoints(service Service) Endpoints {
	return Endpoints{
		ListMerchantRules: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.ListMerchantRules(ctx, id, value.BookID)
			return response(ctx, result, err)
		},
		CreateMerchantRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.CreateMerchantRule(ctx, id, value.BookID, value.MerchantRule)
			return response(ctx, result, err)
		},
		GetMerchantRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.GetMerchantRule(ctx, id, value.BookID, value.RuleID)
			return response(ctx, result, err)
		},
		UpdateMerchantRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.UpdateMerchantRule(ctx, id, value.BookID, value.RuleID, value.MerchantRule)
			return response(ctx, result, err)
		},
		DeleteMerchantRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			err = service.DeleteMerchantRule(ctx, id, value.BookID, value.RuleID)
			return response(ctx, struct{}{}, err)
		},
		ListRecurringRules: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.ListRecurringRules(ctx, id, value.BookID)
			return response(ctx, result, err)
		},
		CreateRecurringRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.CreateRecurringRule(ctx, id, value.BookID, value.RecurringRule)
			return response(ctx, result, err)
		},
		GetRecurringRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.GetRecurringRule(ctx, id, value.BookID, value.RuleID)
			return response(ctx, result, err)
		},
		UpdateRecurringRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.UpdateRecurringRule(ctx, id, value.BookID, value.RuleID, value.RecurringRule)
			return response(ctx, result, err)
		},
		DeleteRecurringRule: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			err = service.DeleteRecurringRule(ctx, id, value.BookID, value.RuleID)
			return response(ctx, struct{}{}, err)
		},
		ListOccurrences: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.ListOccurrences(ctx, id, value.BookID, value.Status)
			return response(ctx, result, err)
		},
		GetOccurrence: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.GetOccurrence(ctx, id, value.BookID, value.OccurrenceID)
			return response(ctx, result, err)
		},
		ConfirmOccurrence: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.ConfirmOccurrence(ctx, id, value.BookID, value.OccurrenceID)
			return response(ctx, result, err)
		},
		SkipOccurrence: func(ctx context.Context, raw interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return response(ctx, nil, err)
			}
			value := raw.(request)
			result, err := service.SkipOccurrence(ctx, id, value.BookID, value.OccurrenceID)
			return response(ctx, result, err)
		},
	}
}
