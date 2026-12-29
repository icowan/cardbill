package financeliability

import (
	"context"
	"encoding/json"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"net/http"
)

func RegisterRoutes(r *mux.Router, e Endpoints, auth func(http.Handler) http.Handler) {
	o := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/books/{bookId}/statements", auth(kithttp.NewServer(e.ListStatements, decodeEmpty, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/liabilities", auth(kithttp.NewServer(e.ListLiabilities, decodeEmpty, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/liabilities", auth(kithttp.NewServer(e.CreateLiability, decodeLiability, encode.FinanceJSONResponse, o...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/liabilities/{id}", auth(kithttp.NewServer(e.UpdateLiability, decodeLiabilityPatch, encode.FinanceJSONResponse, o...))).Methods(http.MethodPatch, http.MethodPut)
	r.Handle("/books/{bookId}/liabilities/{id}", auth(kithttp.NewServer(e.DeleteLiability, decodeEmpty, encode.FinanceJSONResponse, o...))).Methods(http.MethodDelete)
	r.Handle("/books/{bookId}/statements", auth(kithttp.NewServer(e.SaveStatement, decodeStatement, encode.FinanceJSONResponse, o...))).Methods(http.MethodPut)
	r.Handle("/books/{bookId}/statements/{id}/repayments", auth(kithttp.NewServer(e.RecordRepayment, decodeRepayment, encode.FinanceJSONResponse, o...))).Methods(http.MethodPost)
}
func base(r *http.Request) envelope {
	return envelope{BookID: mux.Vars(r)["bookId"], StatementID: mux.Vars(r)["id"], LiabilityID: mux.Vars(r)["id"]}
}
func decodeEmpty(_ context.Context, r *http.Request) (interface{}, error) { return base(r), nil }
func decodeStatement(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if e := json.NewDecoder(r.Body).Decode(&v.Statement); e != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeRepayment(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	v.Repayment.IdempotencyKey = r.Header.Get("Idempotency-Key")
	if e := json.NewDecoder(r.Body).Decode(&v.Repayment); e != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}

func decodeLiability(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if e := json.NewDecoder(r.Body).Decode(&v.Liability); e != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}

func decodeLiabilityPatch(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if e := json.NewDecoder(r.Body).Decode(&v.LiabilityPatch); e != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
