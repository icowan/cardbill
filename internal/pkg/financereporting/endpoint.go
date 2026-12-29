package financereporting

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type envelope struct {
	BookID string
	TaskID string
	Action ActionRequest
}
type Endpoints struct{ Home, SafeToSpend, Weekly, Monthly, Yearly, Categories, UpdateAction, DismissTask endpoint.Endpoint }

func MakeEndpoints(s Service) Endpoints {
	wrap := func(fn func(context.Context, uint, string) (interface{}, error)) endpoint.Endpoint {
		return func(c context.Context, r interface{}) (interface{}, error) {
			id, ok := financeauth.AccountID(c)
			if !ok {
				return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
			}
			v, e := fn(c, id, r.(envelope).BookID)
			return encode.Response{Data: v, Error: e}, nil
		}
	}
	endpoints := Endpoints{Home: wrap(func(c context.Context, id uint, b string) (interface{}, error) { return s.Home(c, id, b) }), SafeToSpend: wrap(func(c context.Context, id uint, b string) (interface{}, error) { return s.SafeToSpend(c, id, b) }), Weekly: wrap(func(c context.Context, id uint, b string) (interface{}, error) { return s.Weekly(c, id, b) }), Monthly: wrap(func(c context.Context, id uint, b string) (interface{}, error) { return s.Monthly(c, id, b) }), Yearly: wrap(func(c context.Context, id uint, b string) (interface{}, error) { return s.Yearly(c, id, b) }), Categories: wrap(func(c context.Context, id uint, b string) (interface{}, error) { return s.Categories(c, id, b) })}
	endpoints.UpdateAction = func(c context.Context, r interface{}) (interface{}, error) {
		id, ok := financeauth.AccountID(c)
		if !ok {
			return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
		}
		v := r.(envelope)
		out, e := s.UpdateAction(c, id, v.BookID, v.Action.Action)
		return encode.Response{Data: out, Error: e}, nil
	}
	endpoints.DismissTask = func(c context.Context, r interface{}) (interface{}, error) {
		id, ok := financeauth.AccountID(c)
		if !ok {
			return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
		}
		v := r.(envelope)
		e := s.DismissTask(c, id, v.BookID, v.TaskID)
		return encode.Response{Data: struct{}{}, Error: e}, nil
	}
	return endpoints
}
