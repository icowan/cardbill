package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/pkg/financebook"
	"github.com/icowan/cardbill/internal/pkg/financeledger"
	"github.com/icowan/cardbill/internal/pkg/financereporting"
	"github.com/icowan/cardbill/internal/pkg/financesession"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func newLedgerHTTPClient(t *testing.T, session *financesession.SessionResponse) func(method, path, key string, input, result any, status int) {
	t.Helper()
	root := t.TempDir()
	cfg := config.Mingzhang{
		Environment: "development", HTTPAddr: ":0", LogLevel: "error", LogFormat: "logfmt", ShutdownTimeout: time.Second,
		Database: config.Database{Driver: "sqlite", SQLitePath: filepath.Join(root, "lunch.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute},
		JWT:      config.JWT{SigningKey: rand.Text() + rand.Text(), Issuer: "lunch-test", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, DevLoginEnabled: true},
		Storage:  config.Storage{Driver: "local", LocalPath: filepath.Join(root, "objects")},
	}
	application, err := New(t.Context(), cfg, true)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, application.Close(context.Background())) })

	return func(method, path, key string, input, result any, status int) {
		t.Helper()
		var body bytes.Buffer
		if input != nil {
			require.NoError(t, json.NewEncoder(&body).Encode(input))
		}
		req := httptest.NewRequest(method, "/api/v1"+path, &body)
		req.Header.Set("Content-Type", "application/json")
		if session.AccessToken != "" {
			req.Header.Set("Authorization", "Bearer "+session.AccessToken)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		application.Handler.ServeHTTP(rec, req)
		var envelope struct {
			Success   bool
			Code      int
			ErrorCode string
			Message   string
			Data      json.RawMessage
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
		require.Equal(t, status, rec.Code, "%s %s %s", method, path, envelope.Message)
		require.Equal(t, status, envelope.Code)
		require.Equal(t, status == http.StatusOK, envelope.Success)
		if status == http.StatusConflict {
			require.Equal(t, "conflict", envelope.ErrorCode)
		}
		if result != nil {
			require.NoError(t, json.Unmarshal(envelope.Data, result))
		}
	}
}
func TestLunchHTTPCreateReplayDeleteRestore(t *testing.T) {
	var session financesession.SessionResponse
	call := newLedgerHTTPClient(t, &session)
	call(http.MethodPost, "/session/wechat", "", map[string]string{"code": "developer", "displayName": "午餐验收"}, &session, 200)
	require.NotEmpty(t, session.AccessToken)
	var books []financebook.BookResponse
	call(http.MethodGet, "/books", "", nil, &books, 200)
	require.Len(t, books, 1)
	book := "/books/" + books[0].ID
	var other financebook.BookResponse
	call(http.MethodPost, "/books", "", map[string]string{"name": "另一账本", "kind": "personal"}, &other, 200)
	otherBook := "/books/" + other.ID
	require.NotEqual(t, book, otherBook)
	var source, untouched financeledger.AccountResponse
	account := financeledger.AccountRequest{Name: "午餐卡", Type: "debit", OpeningBalanceFen: 100000}
	call(http.MethodPost, book+"/accounts", "", account, &source, 200)
	call(http.MethodPost, otherBook+"/accounts", "", account, &untouched, 200)
	require.NotEqual(t, source.ID, untouched.ID)
	call(http.MethodPut, book+"/baselines", "", map[string]int64{"monthlyIncomeFen": 200000}, nil, 200)
	var category financeledger.CategoryResponse
	call(http.MethodPost, book+"/categories", "", map[string]string{"name": "工作午餐", "kind": "expense"}, &category, 200)
	now := time.Now().In(time.FixedZone("CST", 8*3600))
	lunch := financeledger.TransactionRequest{Merchant: "午餐", Kind: "expense", AmountFen: 2560, SourceAccountID: source.ID, CategoryID: category.ID, OccurredAt: now.Format(time.RFC3339)}
	path := book + "/transactions"
	var created financeledger.TransactionResponse
	check := func(count int, balance, available int64) {
		t.Helper()
		var page financeledger.TransactionList
		call(http.MethodGet, path+"?month="+now.Format("2006-01"), "", nil, &page, 200)
		require.Len(t, page.Items, count)
		require.Empty(t, page.NextCursor)
		require.Zero(t, page.Summary.IncomeFen)
		require.Equal(t, int64(count)*2560, page.Summary.SpentFen)
		var accounts []financeledger.AccountResponse
		call(http.MethodGet, book+"/accounts", "", nil, &accounts, 200)
		require.Len(t, accounts, 1)
		require.Equal(t, source.ID, accounts[0].ID)
		require.Equal(t, balance, accounts[0].BalanceFen)
		var home financereporting.HomeSnapshot
		call(http.MethodGet, book+"/home", "", nil, &home, 200)
		require.Equal(t, available, home.SafeToSpend.AmountFen)
		require.Equal(t, page.Summary.SpentFen, home.SafeToSpend.MonthlySpentFen)
		require.Equal(t, page.Summary.SpentFen, home.WeeklySpentFen)
		require.Len(t, home.RecentTransactions, count)
		if count == 1 {
			require.Equal(t, created.ID, page.Items[0].ID)
			require.Equal(t, created.ID, home.RecentTransactions[0].ID)
			require.Equal(t, source.ID, page.Items[0].SourceAccountID)
		}
	}
	check(0, 100000, 200000)
	call(http.MethodPost, path, "lunch-1", lunch, &created, 200)
	require.NotEmpty(t, created.ID)
	require.Equal(t, int64(1), created.Version)
	check(1, 97440, 197440)
	var replay financeledger.TransactionResponse
	call(http.MethodPost, path, "lunch-1", lunch, &replay, 200)
	require.Equal(t, created, replay)
	check(1, 97440, 197440)
	call(http.MethodDelete, otherBook+"/transactions/"+created.ID+"?version=1", "", nil, nil, 409)
	check(1, 97440, 197440)
	detail := path + "/" + created.ID
	call(http.MethodDelete, detail+"?version=1", "", nil, nil, 200)
	check(0, 100000, 200000)
	call(http.MethodGet, detail, "", nil, nil, 404)
	var trash []financeledger.TransactionResponse
	call(http.MethodGet, path+"/trash", "", nil, &trash, 200)
	require.Len(t, trash, 1)
	require.Equal(t, created.ID, trash[0].ID)
	require.Equal(t, int64(2), trash[0].Version)
	call(http.MethodPost, detail+"/restore?version=1", "", nil, nil, 409)
	check(0, 100000, 200000)
	var restored, refreshed financeledger.TransactionResponse
	call(http.MethodPost, detail+"/restore?version=2", "", nil, &restored, 200)
	require.Equal(t, int64(3), restored.Version)
	require.Equal(t, created.ID, restored.ID)
	check(1, 97440, 197440)
	call(http.MethodGet, detail, "", nil, &refreshed, 200)
	require.Equal(t, restored, refreshed)
	require.Equal(t, int64(2560), refreshed.AmountFen)
	require.Equal(t, "午餐", refreshed.Merchant)
	call(http.MethodGet, path+"/trash", "", nil, &trash, 200)
	require.Empty(t, trash)
	check(1, 97440, 197440)
	var otherAccounts []financeledger.AccountResponse
	call(http.MethodGet, otherBook+"/accounts", "", nil, &otherAccounts, 200)
	require.Len(t, otherAccounts, 1)
	require.Equal(t, untouched.ID, otherAccounts[0].ID)
	require.Equal(t, int64(100000), otherAccounts[0].BalanceFen)
}
