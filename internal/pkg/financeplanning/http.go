package financeplanning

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
	r.Handle("/books/{bookId}/baselines", auth(kithttp.NewServer(e.GetBaseline, decodeEmpty, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/baselines", auth(kithttp.NewServer(e.SaveBaseline, decodeBaseline, encode.FinanceJSONResponse, o...))).Methods(http.MethodPut)
	r.Handle("/books/{bookId}/budgets", auth(kithttp.NewServer(e.ListBudgets, decodeEmpty, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/budgets", auth(kithttp.NewServer(e.SaveBudget, decodeBudget, encode.FinanceJSONResponse, o...))).Methods(http.MethodPut)
	r.Handle("/books/{bookId}/goals", auth(kithttp.NewServer(e.ListGoals, decodeEmpty, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/goals", auth(kithttp.NewServer(e.SaveGoal, decodeGoal, encode.FinanceJSONResponse, o...))).Methods(http.MethodPut)
}
func base(r *http.Request) envelope                                       { return envelope{BookID: mux.Vars(r)["bookId"]} }
func decodeEmpty(_ context.Context, r *http.Request) (interface{}, error) { return base(r), nil }
func decodeBaseline(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if err := json.NewDecoder(r.Body).Decode(&v.Baseline); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeBudget(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if err := json.NewDecoder(r.Body).Decode(&v.Budget); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeGoal(_ context.Context, r *http.Request) (interface{}, error) {
	v := base(r)
	if err := json.NewDecoder(r.Body).Decode(&v.Goal); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
