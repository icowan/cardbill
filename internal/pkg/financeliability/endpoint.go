package financeliability

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type envelope struct {
	BookID, StatementID, LiabilityID string
	Statement                        StatementRequest
	Repayment                        RepaymentRequest
	Liability                        LiabilityRequest
	LiabilityPatch                   LiabilityPatchRequest
}
type Endpoints struct{ ListStatements, ListLiabilities, CreateLiability, UpdateLiability, DeleteLiability, SaveStatement, RecordRepayment endpoint.Endpoint }

func MakeEndpoints(s Service) Endpoints {
	wrap := func(fn func(context.Context, uint, envelope) (interface{}, error)) endpoint.Endpoint {
		return func(c context.Context, r interface{}) (interface{}, error) {
			id, ok := financeauth.AccountID(c)
			if !ok {
				return encode.Response{Error: encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")}, nil
			}
			v, e := fn(c, id, r.(envelope))
			return encode.Response{Data: v, Error: e}, nil
		}
	}
	return Endpoints{ListStatements: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.ListStatements(c, id, r.BookID)
	}), ListLiabilities: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.ListLiabilities(c, id, r.BookID)
	}), CreateLiability: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.CreateLiability(c, id, r.BookID, r.Liability)
	}), UpdateLiability: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.UpdateLiability(c, id, r.BookID, r.LiabilityID, r.LiabilityPatch)
	}), DeleteLiability: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return struct{}{}, s.DeleteLiability(c, id, r.BookID, r.LiabilityID)
	}), SaveStatement: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.SaveStatement(c, id, r.BookID, r.Statement)
	}), RecordRepayment: wrap(func(c context.Context, id uint, r envelope) (interface{}, error) {
		return s.RecordRepayment(c, id, r.BookID, r.StatementID, r.Repayment)
	})}
}
