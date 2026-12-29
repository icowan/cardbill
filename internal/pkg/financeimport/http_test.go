package financeimport

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/stretchr/testify/require"
)

const testImportRouteBookID = "33333333-3333-7333-8333-333333333333"

func TestImportDecodersRejectInvalidPathUUID(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		body string
		fn   func(context.Context, *http.Request) (interface{}, error)
	}{
		{name: "book", vars: map[string]string{"bookId": "book-a"}, fn: decodeCreate},
		{name: "job", vars: map[string]string{"bookId": testImportRouteBookID, "jobId": "job-1"}, fn: decodeJob},
		{name: "mapping book", vars: map[string]string{"bookId": "book-a", "jobId": testImportRouteBookID}, body: `{}`, fn: decodeMapping},
		{name: "confirm job", vars: map[string]string{"bookId": testImportRouteBookID, "jobId": "job-1"}, body: `{}`, fn: decodeConfirm},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var body io.Reader = http.NoBody
			if test.body != "" {
				body = strings.NewReader(test.body)
			}
			request := httptest.NewRequest(http.MethodPost, "/", body)
			request = mux.SetURLVars(request, test.vars)
			_, err := test.fn(context.Background(), request)
			financeErr := encode.AsFinanceError(err)
			require.Equal(t, encode.FinanceValidation, financeErr.Code)
			require.Equal(t, http.StatusBadRequest, financeErr.HTTPStatus)
		})
	}
}

func TestImportRouteRejectsInvalidPathUUIDBeforeEndpoint(t *testing.T) {
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(nil), func(next http.Handler) http.Handler { return next })
	request := httptest.NewRequest(http.MethodGet, "/books/"+testImportRouteBookID+"/imports/not-a-uuid", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusBadRequest, response.Code)
	var envelope struct {
		ErrorCode string `json:"errorCode"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	require.Equal(t, string(encode.FinanceValidation), envelope.ErrorCode)
}
