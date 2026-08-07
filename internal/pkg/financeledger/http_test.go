package financeledger

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/stretchr/testify/require"
)

func TestRegisterRoutesAccountRulePatch(t *testing.T) {
	var received requestEnvelope
	endpoints := Endpoints{
		UpdateAccount: func(_ context.Context, request interface{}) (interface{}, error) {
			received = request.(requestEnvelope)
			return encode.Response{Data: AccountResponse{ID: received.AccountID, IncludeInNetWorth: received.AccountRule.IncludeInNetWorth}}, nil
		},
	}
	router := mux.NewRouter()
	RegisterRoutes(router, endpoints, func(next http.Handler) http.Handler { return next })

	request := httptest.NewRequest(http.MethodPatch, "/books/book-1/accounts/account-1/rules", strings.NewReader(`{"includeInNetWorth":false}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "book-1", received.BookID)
	require.Equal(t, "account-1", received.AccountID)
	require.False(t, received.AccountRule.IncludeInNetWorth)
	var envelope struct {
		Data AccountResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	require.False(t, envelope.Data.IncludeInNetWorth)
}

func TestRegisterRoutesCategoryPost(t *testing.T) {
	var received requestEnvelope
	endpoints := Endpoints{
		CreateCategory: func(_ context.Context, request interface{}) (interface{}, error) {
			received = request.(requestEnvelope)
			return encode.Response{Data: CategoryResponse{ID: "category-1", Name: received.CategoryInput.Name, Kind: received.CategoryInput.Kind}}, nil
		},
	}
	router := mux.NewRouter()
	RegisterRoutes(router, endpoints, func(next http.Handler) http.Handler { return next })

	request := httptest.NewRequest(http.MethodPost, "/books/book-1/categories", strings.NewReader(`{"name":"加油","kind":"expense"}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "book-1", received.BookID)
	require.Equal(t, CategoryRequest{Name: "加油", Kind: "expense"}, received.CategoryInput)
}
