package financerecognition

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

func TestRecognitionDecodersRejectInvalidPathUUID(t *testing.T) {
	validJobID := testRouteJobID
	tests := []struct {
		name string
		vars map[string]string
		body string
		fn   func(context.Context, *http.Request) (interface{}, error)
	}{
		{name: "book", vars: map[string]string{"bookId": "book-a"}, body: `{"text":"消费通知"}`, fn: decodeCreate},
		{name: "job", vars: map[string]string{"bookId": testRouteBookID, "jobId": "job-1"}, fn: decodeJob},
		{name: "draft", vars: map[string]string{"bookId": testRouteBookID, "jobId": validJobID, "draftId": "draft-1"}, body: `{}`, fn: decodeDraft},
		{name: "confirm book", vars: map[string]string{"bookId": "book-a", "jobId": validJobID}, body: `{}`, fn: decodeConfirm},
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

func TestRecognitionRouteRejectsInvalidPathUUIDBeforeEndpoint(t *testing.T) {
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(nil), func(next http.Handler) http.Handler { return next })
	request := httptest.NewRequest(http.MethodGet, "/books/"+testRouteBookID+"/recognition/jobs/not-a-uuid", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusBadRequest, response.Code)
	var envelope struct {
		ErrorCode string `json:"errorCode"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	require.Equal(t, string(encode.FinanceValidation), envelope.ErrorCode)
}
