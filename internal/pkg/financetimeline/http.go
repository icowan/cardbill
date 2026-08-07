package financetimeline

import (
	"context"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

func RegisterRoutes(r *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/books/{bookId}/calendar", auth(kithttp.NewServer(endpoints.Calendar, decodeCalendar, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/timeline", auth(kithttp.NewServer(endpoints.Timeline, decodeTimeline, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
}

func decodeCalendar(_ context.Context, r *http.Request) (interface{}, error) {
	return request{BookID: mux.Vars(r)["bookId"], Month: r.URL.Query().Get("month")}, nil
}

func decodeTimeline(_ context.Context, r *http.Request) (interface{}, error) {
	query := r.URL.Query()
	return request{BookID: mux.Vars(r)["bookId"], From: query.Get("from"), To: query.Get("to"), Types: query["types"]}, nil
}
