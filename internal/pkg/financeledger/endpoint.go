package financeledger

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type requestEnvelope struct {
	BookID, AccountID, TransactionID, IdempotencyKey, BodyHash, Cursor, Status, Category string
	Version                                                                              int64
	Account                                                                              AccountRequest
	AccountRule                                                                          AccountRuleRequest
	AccountPatch                                                                         AccountPatchRequest
	CategoryInput                                                                        CategoryRequest
	Transaction                                                                          TransactionRequest
}
type Endpoints struct{ ListAccounts, CreateAccount, UpdateAccount, PatchAccount, ListCategories, CreateCategory, ListTransactions, ListTrash, GetTransaction, CreateTransaction, UpdateTransaction, DeleteTransaction, RestoreTransaction endpoint.Endpoint }

func accountID(ctx context.Context) (uint, error) {
	id, ok := financeauth.AccountID(ctx)
	if !ok {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")
	}
	return id, nil
}
func MakeEndpoints(s Service) Endpoints {
	wrap := func(fn func(context.Context, uint, requestEnvelope) (interface{}, error)) endpoint.Endpoint {
		return func(ctx context.Context, r interface{}) (interface{}, error) {
			id, err := accountID(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			data, err := fn(ctx, id, r.(requestEnvelope))
			return encode.Response{Data: data, Error: err}, nil
		}
	}
	return Endpoints{ListAccounts: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.ListAccounts(ctx, id, r.BookID)
	}), CreateAccount: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.CreateAccount(ctx, id, r.BookID, r.Account)
	}), UpdateAccount: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.UpdateAccount(ctx, id, r.BookID, r.AccountID, r.AccountRule)
	}), PatchAccount: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.PatchAccount(ctx, id, r.BookID, r.AccountID, r.AccountPatch)
	}), ListCategories: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.ListCategories(ctx, id, r.BookID)
	}), CreateCategory: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.CreateCategory(ctx, id, r.BookID, r.CategoryInput)
	}), ListTransactions: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.ListTransactions(ctx, id, r.BookID, r.Cursor, r.Status, r.Category)
	}), ListTrash: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.ListTrash(ctx, id, r.BookID)
	}), GetTransaction: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.GetTransaction(ctx, id, r.BookID, r.TransactionID)
	}), CreateTransaction: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.CreateTransaction(ctx, id, r.BookID, r.IdempotencyKey, r.BodyHash, r.Transaction)
	}), UpdateTransaction: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.UpdateTransaction(ctx, id, r.BookID, r.TransactionID, r.Transaction)
	}), DeleteTransaction: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return struct{}{}, s.DeleteTransaction(ctx, id, r.BookID, r.TransactionID, r.Version)
	}), RestoreTransaction: wrap(func(ctx context.Context, id uint, r requestEnvelope) (interface{}, error) {
		return s.RestoreTransaction(ctx, id, r.BookID, r.TransactionID, r.Version)
	})}
}
