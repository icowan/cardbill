package financeledger

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"io"
	"net/http"
	"strconv"
)

func RegisterRoutes(r *mux.Router, e Endpoints, auth func(http.Handler) http.Handler) {
	opt := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/books/{bookId}/accounts", auth(kithttp.NewServer(e.ListAccounts, decodeEnvelope, encode.FinanceJSONResponse, opt...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/accounts", auth(kithttp.NewServer(e.CreateAccount, decodeAccount, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/accounts/{accountId}", auth(kithttp.NewServer(e.PatchAccount, decodeAccountPatch, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPatch, http.MethodPut)
	r.Handle("/books/{bookId}/accounts/{accountId}/rules", auth(kithttp.NewServer(e.UpdateAccount, decodeAccountRule, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPatch, http.MethodPut)
	r.Handle("/books/{bookId}/categories", auth(kithttp.NewServer(e.ListCategories, decodeEnvelope, encode.FinanceJSONResponse, opt...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/categories", auth(kithttp.NewServer(e.CreateCategory, decodeCategory, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/transactions", auth(kithttp.NewServer(e.ListTransactions, decodeEnvelope, encode.FinanceJSONResponse, opt...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/transactions", auth(kithttp.NewServer(e.CreateTransaction, decodeTransaction, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/transactions/trash", auth(kithttp.NewServer(e.ListTrash, decodeEnvelope, encode.FinanceJSONResponse, opt...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/transactions/{id}", auth(kithttp.NewServer(e.GetTransaction, decodeEnvelope, encode.FinanceJSONResponse, opt...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/transactions/{id}", auth(kithttp.NewServer(e.UpdateTransaction, decodeTransaction, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPut)
	r.Handle("/books/{bookId}/transactions/{id}", auth(kithttp.NewServer(e.DeleteTransaction, decodeEnvelope, encode.FinanceJSONResponse, opt...))).Methods(http.MethodDelete)
	r.Handle("/books/{bookId}/transactions/{id}/restore", auth(kithttp.NewServer(e.RestoreTransaction, decodeEnvelope, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPost)
}
func base(r *http.Request) requestEnvelope {
	q := r.URL.Query()
	vars := mux.Vars(r)
	version, _ := strconv.ParseInt(q.Get("version"), 10, 64)
	return requestEnvelope{BookID: vars["bookId"], AccountID: vars["accountId"], TransactionID: vars["id"], Cursor: q.Get("cursor"), TransactionQuery: TransactionQuery{Status: q.Get("status"), Category: q.Get("category"), Month: q.Get("month"), CategoryID: q.Get("categoryId")}, Version: version, IdempotencyKey: r.Header.Get("Idempotency-Key")}
}
func decodeEnvelope(_ context.Context, r *http.Request) (interface{}, error) { return base(r), nil }
func decodeAccount(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if err := json.NewDecoder(r.Body).Decode(&v.Account); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeAccountRule(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if err := json.NewDecoder(r.Body).Decode(&v.AccountRule); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeAccountPatch(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if err := json.NewDecoder(r.Body).Decode(&v.AccountPatch); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeCategory(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if err := json.NewDecoder(r.Body).Decode(&v.CategoryInput); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeTransaction(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(append([]byte(v.BookID+"\n"), body...))
	v.BodyHash = hex.EncodeToString(sum[:])
	if err := json.Unmarshal(body, &v.Transaction); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	if v.Version == 0 {
		v.Version = v.Transaction.Version
	}
	return v, nil
}
