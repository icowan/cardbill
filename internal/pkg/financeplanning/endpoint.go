package financeplanning

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type envelope struct {
	BookID   string
	Baseline BaselineRequest
	Budget   BudgetRequest
	Goal     GoalRequest
}
type Endpoints struct{ GetBaseline, SaveBaseline, ListBudgets, SaveBudget, ListGoals, SaveGoal endpoint.Endpoint }

func MakeEndpoints(s Service) Endpoints {
	wrap := func(fn func(context.Context, uint, envelope) (interface{}, error)) endpoint.Endpoint {
		return func(ctx context.Context, r interface{}) (interface{}, error) {
			id, ok := financeauth.AccountID(ctx)
			if !ok {
				return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
			}
			v, err := fn(ctx, id, r.(envelope))
			return encode.Response{Data: v, Error: err}, nil
		}
	}
	return Endpoints{GetBaseline: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.GetBaseline(c, id, r.BookID)
	}), SaveBaseline: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.SaveBaseline(c, id, r.BookID, r.Baseline)
	}), ListBudgets: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.ListBudgets(c, id, r.BookID)
	}), SaveBudget: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.SaveBudget(c, id, r.BookID, r.Budget)
	}), ListGoals: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) { return s.ListGoals(c, id, r.BookID) }), SaveGoal: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.SaveGoal(c, id, r.BookID, r.Goal)
	})}
}
