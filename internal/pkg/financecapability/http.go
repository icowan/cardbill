package financecapability

import (
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

func RegisterRoutes(router *mux.Router, endpoints Endpoints) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	router.Handle("/capabilities", kithttp.NewServer(endpoints.Get, kithttp.NopRequestDecoder, encode.FinanceJSONResponse, options...)).Methods(http.MethodGet)
}
