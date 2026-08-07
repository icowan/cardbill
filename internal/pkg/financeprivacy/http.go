package financeprivacy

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
	r.Handle("/profile/privacy-preferences", auth(kithttp.NewServer(endpoints.Get, decodeEmpty, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/profile/privacy-preferences", auth(kithttp.NewServer(endpoints.Update, decodeUpdate, encode.FinanceJSONResponse, options...))).Methods(http.MethodPut)
}

func decodeEmpty(context.Context, *http.Request) (interface{}, error) { return struct{}{}, nil }

func decodeUpdate(_ context.Context, request *http.Request) (interface{}, error) {
	var payload UpdateRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return payload, nil
}
