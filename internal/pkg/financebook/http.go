package financebook

import (
	"context"
	"encoding/json"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"net/http"
)

func RegisterRoutes(r *mux.Router, e Endpoints, auth func(http.Handler) http.Handler) {
	opt := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/books", auth(kithttp.NewServer(e.List, decodeList, encode.FinanceJSONResponse, opt...))).Methods(http.MethodGet)
	r.Handle("/books", auth(kithttp.NewServer(e.Create, decodeCreate, encode.FinanceJSONResponse, opt...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}", auth(kithttp.NewServer(e.Get, decodeGet, encode.FinanceJSONResponse, opt...))).Methods(http.MethodGet)
}
func decodeList(context.Context, *http.Request) (interface{}, error) { return bookRequest{}, nil }
func decodeGet(_ context.Context, r *http.Request) (interface{}, error) {
	return bookRequest{BookID: mux.Vars(r)["bookId"]}, nil
}
func decodeCreate(_ context.Context, r *http.Request) (interface{}, error) {
	var v CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return bookRequest{Create: v}, nil
}
