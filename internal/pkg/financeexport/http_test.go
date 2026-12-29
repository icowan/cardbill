package financeexport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
)

const httpDownloadToken = "download-token-plain"

type httpExportRepository struct {
	repexport.Repository
	task         *types.FinanceExportTask
	consumeCalls int
	events       *[]string
}

func (r *httpExportRepository) Create(context.Context, uint, repexport.CreateInput, time.Time) (*types.FinanceExportTask, error) {
	return r.task, nil
}

func (r *httpExportRepository) Get(context.Context, uint, string, time.Time) (*types.FinanceExportTask, error) {
	return r.task, nil
}

func (r *httpExportRepository) GenerateDownloadToken(context.Context, uint, string, time.Time) (string, error) {
	return httpDownloadToken, nil
}

func (r *httpExportRepository) ConsumeDownloadToken(_ context.Context, _ uint, _ string, tokenHash string, now time.Time) (*types.FinanceExportTask, error) {
	if r.events != nil {
		*r.events = append(*r.events, "consume")
	}
	if r.task.DownloadTokenConsumedAt != nil {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "下载令牌已使用")
	}
	if r.task.DownloadTokenHash != tokenHash {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "下载令牌无效")
	}
	r.consumeCalls++
	consumedAt := now
	r.task.DownloadTokenConsumedAt = &consumedAt
	return r.task, nil
}

func (r *httpExportRepository) MarkFailed(context.Context, string, string, time.Time) error {
	return nil
}

type httpArchiveStorage struct {
	content   []byte
	err       error
	openCalls int
	events    *[]string
}

func (s *httpArchiveStorage) Open(context.Context, string) (io.ReadCloser, error) {
	s.openCalls++
	if s.events != nil {
		*s.events = append(*s.events, "open")
	}
	if s.err != nil {
		return nil, s.err
	}
	return io.NopCloser(bytes.NewReader(s.content)), nil
}

func downloadHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func readyHTTPTask() *types.FinanceExportTask {
	return &types.FinanceExportTask{
		PublicID:          "export-http",
		AccountID:         9,
		Scope:             repexport.ScopeProfile,
		Status:            repexport.StatusReady,
		ObjectKey:         "exports/export-http.zip",
		DownloadTokenHash: downloadHash(httpDownloadToken),
		ExpiresAt:         time.Now().UTC().Add(24 * time.Hour),
	}
}

func exportRouter(repository *httpExportRepository, storage ArchiveStorage, authenticated bool) *mux.Router {
	router := mux.NewRouter()
	auth := func(next http.Handler) http.Handler { return next }
	if authenticated {
		auth = func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				next.ServeHTTP(writer, request.WithContext(financeauth.WithAccountID(request.Context(), 9)))
			})
		}
	}
	RegisterRoutes(router, MakeEndpoints(NewService(
		repository,
		WithEnqueuer(EnqueuerFunc(func(context.Context, string) error { return nil })),
		WithArchiveStorage(storage),
	)), auth)
	return router
}

func performRequest(router http.Handler, method, path string, body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestDataExportHTTPContractUsesProfileRoutesAndDoesNotReturnTokenAtCreate(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &httpExportRepository{task: &types.FinanceExportTask{PublicID: "export-http", AccountID: 9, Scope: repexport.ScopeProfile, Status: repexport.StatusPreparing, ExpiresAt: now.Add(24 * time.Hour)}}
	router := exportRouter(repository, &httpArchiveStorage{}, true)

	response := performRequest(router, http.MethodPost, "/profile/data-exports", []byte(`{"scope":"profile"}`))
	require.Equal(t, http.StatusOK, response.Code)
	var envelope struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope))
	require.Equal(t, map[string]any{"exportId": "export-http", "status": repexport.StatusPreparing, "expiresAt": now.Add(24 * time.Hour).Format(time.RFC3339)}, envelope.Data)

	response = performRequest(router, http.MethodGet, "/profile/data-exports/export-http", nil)
	require.Equal(t, http.StatusOK, response.Code)
	response = performRequest(router, http.MethodPost, "/profile/data-exports/export-http/download-token", nil)
	require.Equal(t, http.StatusOK, response.Code)

	response = performRequest(router, http.MethodPost, "/exports", []byte(`{"scope":"profile"}`))
	require.Equal(t, http.StatusNotFound, response.Code)
}

func TestDownloadMissingArchiveDoesNotConsumeToken(t *testing.T) {
	repository := &httpExportRepository{task: readyHTTPTask()}
	storage := &httpArchiveStorage{err: os.ErrNotExist}
	response := performRequest(exportRouter(repository, storage, true), http.MethodGet, "/profile/data-exports/export-http/download?token="+httpDownloadToken, nil)

	require.Equal(t, http.StatusNotFound, response.Code)
	require.Zero(t, repository.consumeCalls)
	require.Nil(t, repository.task.DownloadTokenConsumedAt)
	require.Equal(t, 1, storage.openCalls)
}

func TestDownloadWrongTokenDoesNotOpenOrConsumeArchive(t *testing.T) {
	repository := &httpExportRepository{task: readyHTTPTask()}
	storage := &httpArchiveStorage{content: []byte("zip-content")}
	response := performRequest(exportRouter(repository, storage, true), http.MethodGet, "/profile/data-exports/export-http/download?token=wrong-token", nil)

	require.Equal(t, http.StatusForbidden, response.Code)
	require.Zero(t, storage.openCalls)
	require.Zero(t, repository.consumeCalls)
}

func TestDownloadStreamsZipOnceWithAttachmentHeaders(t *testing.T) {
	events := []string{}
	repository := &httpExportRepository{task: readyHTTPTask(), events: &events}
	archive := []byte("PK\x03\x04zip-content")
	storage := &httpArchiveStorage{content: archive, events: &events}
	router := exportRouter(repository, storage, true)
	path := "/profile/data-exports/export-http/download?token=" + httpDownloadToken

	first := performRequest(router, http.MethodGet, path, nil)
	require.Equal(t, http.StatusOK, first.Code)
	require.Equal(t, "application/zip", first.Header().Get("Content-Type"))
	require.Equal(t, "attachment; filename=mingzhang-export-http.zip", first.Header().Get("Content-Disposition"))
	require.Equal(t, "nosniff", first.Header().Get("X-Content-Type-Options"))
	require.Equal(t, archive, first.Body.Bytes())
	require.NotContains(t, first.Body.String(), "objectKey")
	require.Equal(t, 1, repository.consumeCalls)
	require.Equal(t, 1, storage.openCalls)
	require.Equal(t, []string{"open", "consume"}, events)

	second := performRequest(router, http.MethodGet, path, nil)
	require.Equal(t, http.StatusConflict, second.Code)
	require.Equal(t, 1, repository.consumeCalls)
	require.Equal(t, 1, storage.openCalls)
	require.Equal(t, []string{"open", "consume"}, events)
}

func TestDownloadRouteRequiresAuthentication(t *testing.T) {
	repository := &httpExportRepository{task: readyHTTPTask()}
	storage := &httpArchiveStorage{content: []byte("zip-content")}
	response := performRequest(exportRouter(repository, storage, false), http.MethodGet, "/profile/data-exports/export-http/download?token="+httpDownloadToken, nil)

	require.Equal(t, http.StatusUnauthorized, response.Code)
	require.Zero(t, storage.openCalls)
	require.Zero(t, repository.consumeCalls)
	var envelope map[string]any
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope))
}
