package financeprivacy

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"

	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	privacyrepo "github.com/icowan/cardbill/internal/repository/financeprivacy"
	"github.com/icowan/cardbill/internal/repository/types"
)

type httpPrivacyRepository struct {
	privacyrepo.Repository
	preference *types.FinancePrivacyPreference
}

func (r *httpPrivacyRepository) Get(context.Context, uint) (*types.FinancePrivacyPreference, error) {
	return r.preference, nil
}

func (r *httpPrivacyRepository) Upsert(context.Context, uint, string, bool) (*types.FinancePrivacyPreference, error) {
	return r.preference, nil
}

func TestPrivacyHTTPContractUsesProfileRoute(t *testing.T) {
	router := mux.NewRouter()
	repository := &httpPrivacyRepository{preference: &types.FinancePrivacyPreference{
		OriginalImageRetention: types.PrivacyOriginalImageRetentionDeleteAfterProcessing,
	}}
	RegisterRoutes(router, MakeEndpoints(NewService(repository)), func(next http.Handler) http.Handler { return next })

	call := func(method, path string, body []byte) int {
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req = req.WithContext(financeauth.WithAccountID(req.Context(), 9))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code == http.StatusOK {
			var envelope map[string]any
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope))
		}
		return response.Code
	}

	require.Equal(t, http.StatusOK, call(http.MethodGet, "/profile/privacy-preferences", nil))
	require.Equal(t, http.StatusOK, call(http.MethodPut, "/profile/privacy-preferences", []byte(`{"analyticsConsent":true}`)))
	require.Equal(t, http.StatusNotFound, call(http.MethodGet, "/privacy-preferences", nil))
}
