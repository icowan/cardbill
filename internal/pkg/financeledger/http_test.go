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

func TestRegisterRoutesAccountRulePut(t *testing.T) {
	var received requestEnvelope
	endpoints := Endpoints{
		UpdateAccount: func(_ context.Context, request interface{}) (interface{}, error) {
			received = request.(requestEnvelope)
			return encode.Response{Data: AccountResponse{ID: received.AccountID, IncludeInNetWorth: received.AccountRule.IncludeInNetWorth}}, nil
		},
	}
	router := mux.NewRouter()
	RegisterRoutes(router, endpoints, func(next http.Handler) http.Handler { return next })

	request := httptest.NewRequest(http.MethodPut, "/books/book-1/accounts/account-1/rules", strings.NewReader(`{"includeInNetWorth":false}`))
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

func TestRegisterRoutesAccountDetailsPutPreservesExplicitZeroValues(t *testing.T) {
	var received requestEnvelope
	endpoints := Endpoints{
		PatchAccount: func(_ context.Context, request interface{}) (interface{}, error) {
			received = request.(requestEnvelope)
			return encode.Response{Data: AccountResponse{ID: received.AccountID}}, nil
		},
	}
	router := mux.NewRouter()
	RegisterRoutes(router, endpoints, func(next http.Handler) http.Handler { return next })

	request := httptest.NewRequest(http.MethodPut, "/books/book-1/accounts/account-1", strings.NewReader(`{"balanceFen":0,"includeInNetWorth":false,"lastFour":"1234","recognitionAliases":[]}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "book-1", received.BookID)
	require.Equal(t, "account-1", received.AccountID)
	require.NotNil(t, received.AccountPatch.BalanceFen)
	require.Zero(t, *received.AccountPatch.BalanceFen)
	require.NotNil(t, received.AccountPatch.IncludeInNetWorth)
	require.False(t, *received.AccountPatch.IncludeInNetWorth)
	require.NotNil(t, received.AccountPatch.RecognitionAliases)
	require.Empty(t, *received.AccountPatch.RecognitionAliases)
}

func TestRegisterRoutesAccountDetailsPatchRejectsInvalidJSON(t *testing.T) {
	called := false
	endpoints := Endpoints{
		PatchAccount: func(_ context.Context, _ interface{}) (interface{}, error) {
			called = true
			return encode.Response{}, nil
		},
	}
	router := mux.NewRouter()
	RegisterRoutes(router, endpoints, func(next http.Handler) http.Handler { return next })

	request := httptest.NewRequest(http.MethodPatch, "/books/book-1/accounts/account-1", strings.NewReader(`{"name":`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusBadRequest, response.Code)
	require.False(t, called)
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
