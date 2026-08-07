package financerecurring

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
	"github.com/stretchr/testify/require"
)

func TestHTTPRoutesExtractAccountAndBook(t *testing.T) {
	spy := &recurringEndpointServiceSpy{}
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(spy), func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			ctx := financeauth.WithAccountID(request.Context(), 42)
			next.ServeHTTP(writer, request.WithContext(ctx))
		})
	})

	request := httptest.NewRequest(http.MethodGet, "/books/book-1/category-rules", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, uint(42), spy.accountID)
	require.Equal(t, "book-1", spy.bookID)
	var payload map[string]interface{}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	require.Equal(t, true, payload["success"])

	badJSON := httptest.NewRequest(http.MethodPost, "/books/book-1/category-rules", strings.NewReader("{"))
	badResponse := httptest.NewRecorder()
	router.ServeHTTP(badResponse, badJSON)
	require.Equal(t, http.StatusBadRequest, badResponse.Code)
}

func TestHTTPRouteRejectsMissingAccountContext(t *testing.T) {
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(&recurringEndpointServiceSpy{}), func(next http.Handler) http.Handler {
		return next
	})

	request := httptest.NewRequest(http.MethodGet, "/books/book-1/category-rules", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusUnauthorized, response.Code)
}

func TestHTTPMerchantRulePatchPreservesExplicitZeroPriority(t *testing.T) {
	spy := &recurringEndpointServiceSpy{}
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(spy), func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			ctx := financeauth.WithAccountID(request.Context(), 42)
			next.ServeHTTP(writer, request.WithContext(ctx))
		})
	})

	request := httptest.NewRequest(http.MethodPatch, "/books/book-1/category-rules/rule-1", strings.NewReader(`{"priority":0}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.NotNil(t, spy.priority)
	require.Zero(t, *spy.priority)
}

type recurringEndpointServiceSpy struct {
	Service
	accountID uint
	bookID    string
	priority  *int
}

func (s *recurringEndpointServiceSpy) ListMerchantRules(_ context.Context, accountID uint, bookID string) ([]recurringrepo.MerchantRule, error) {
	s.accountID = accountID
	s.bookID = bookID
	return []recurringrepo.MerchantRule{}, nil
}

func (s *recurringEndpointServiceSpy) UpdateMerchantRule(_ context.Context, accountID uint, bookID, _ string, req MerchantRuleRequest) (*recurringrepo.MerchantRule, error) {
	s.accountID = accountID
	s.bookID = bookID
	s.priority = req.Priority
	var priority int
	if req.Priority != nil {
		priority = *req.Priority
	}
	return &recurringrepo.MerchantRule{Priority: priority}, nil
}
