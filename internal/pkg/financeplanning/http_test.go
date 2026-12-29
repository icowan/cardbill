package financeplanning

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/stretchr/testify/require"
)

func TestRegisterRoutesBudgetUpdateDecodesPublicID(t *testing.T) {
	var received envelope
	endpoints := Endpoints{
		SaveBudget: func(_ context.Context, request interface{}) (interface{}, error) {
			received = request.(envelope)
			return encode.Response{Data: BudgetResponse{ID: received.Budget.ID, LimitFen: received.Budget.LimitFen}}, nil
		},
	}
	router := mux.NewRouter()
	RegisterRoutes(router, endpoints, func(next http.Handler) http.Handler { return next })

	request := httptest.NewRequest(http.MethodPut, "/books/book-1/budgets", strings.NewReader(`{"id":"budget-1","categoryId":"category-1","period":"2026-08","limitFen":0}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "book-1", received.BookID)
	require.Equal(t, "budget-1", received.Budget.ID)
	require.Zero(t, received.Budget.LimitFen)
}

func TestRegisterRoutesGoalUpdateDecodesZeroSavedAmount(t *testing.T) {
	var received envelope
	endpoints := Endpoints{
		SaveGoal: func(_ context.Context, request interface{}) (interface{}, error) {
			received = request.(envelope)
			return encode.Response{Data: GoalResponse{ID: received.Goal.ID, SavedFen: received.Goal.SavedFen}}, nil
		},
	}
	router := mux.NewRouter()
	RegisterRoutes(router, endpoints, func(next http.Handler) http.Handler { return next })

	request := httptest.NewRequest(http.MethodPut, "/books/book-1/goals", strings.NewReader(`{"id":"goal-1","name":"旅行","targetFen":100000,"savedFen":0,"dueAt":"2026-12-31T00:00:00Z"}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "goal-1", received.Goal.ID)
	require.Zero(t, received.Goal.SavedFen)
}
