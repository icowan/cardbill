package financenotification

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

func RegisterRoutes(r *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/notification-templates", auth(kithttp.NewServer(endpoints.Get, decodeBook, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/notification-preferences", auth(kithttp.NewServer(endpoints.Get, decodeBook, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/notification-preferences", auth(kithttp.NewServer(endpoints.Update, decodePreferences, encode.FinanceJSONResponse, options...))).Methods(http.MethodPut)
	r.Handle("/notification-subscriptions/authorize", auth(kithttp.NewServer(endpoints.Authorize, decodeAuthorization, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
}

func decodeBook(_ context.Context, request *http.Request) (interface{}, error) {
	return bookRequest{BookID: mux.Vars(request)["bookId"]}, nil
}

func decodePreferences(_ context.Context, request *http.Request) (interface{}, error) {
	var preferences PreferencesRequest
	if err := json.NewDecoder(request.Body).Decode(&preferences); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return bookRequest{BookID: mux.Vars(request)["bookId"], Preferences: preferences}, nil
}

func decodeAuthorization(_ context.Context, request *http.Request) (interface{}, error) {
	var authorization AuthorizeRequest
	if err := json.NewDecoder(request.Body).Decode(&authorization); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return bookRequest{Authorization: authorization}, nil
}
