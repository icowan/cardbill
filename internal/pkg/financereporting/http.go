package financereporting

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
	r.Handle("/books/{bookId}/home", auth(kithttp.NewServer(e.Home, decode, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/safe-to-spend/recalculate", auth(kithttp.NewServer(e.SafeToSpend, decode, encode.FinanceJSONResponse, o...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/reports/weekly/current", auth(kithttp.NewServer(e.Weekly, decode, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/reports/weekly/current/action", auth(kithttp.NewServer(e.UpdateAction, decodeAction, encode.FinanceJSONResponse, o...))).Methods(http.MethodPut)
	r.Handle("/books/{bookId}/tasks/{taskId}", auth(kithttp.NewServer(e.DismissTask, decode, encode.FinanceJSONResponse, o...))).Methods(http.MethodDelete)
	r.Handle("/books/{bookId}/reports/monthly", auth(kithttp.NewServer(e.Monthly, decode, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/reports/yearly", auth(kithttp.NewServer(e.Yearly, decode, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/reports/categories", auth(kithttp.NewServer(e.Categories, decode, encode.FinanceJSONResponse, o...))).Methods(http.MethodGet)
}
func decode(_ context.Context, r *http.Request) (interface{}, error) {
	return envelope{BookID: mux.Vars(r)["bookId"], TaskID: mux.Vars(r)["taskId"]}, nil
}
func decodeAction(_ context.Context, r *http.Request) (interface{}, error) {
	v := envelope{BookID: mux.Vars(r)["bookId"]}
	if err := json.NewDecoder(r.Body).Decode(&v.Action); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
