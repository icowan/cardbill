package financeledger

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/mingzhang/auth"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/stretchr/testify/require"
)

func TestLedgerFilterBeforePagination(t *testing.T) {
	ctx := t.Context()
	db, err := database.Open(ctx, config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "ledger.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	defer func() { require.NoError(t, db.SQLCloser()) }()
	require.NoError(t, db.Migrate(ctx, "up"))
	repo := financecore.New(db.Gorm)
	user, err := repo.FindOrCreateDevUser(ctx, "ledger", "流水")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	book := books[0].PublicID
	account, err := repo.CreateAccount(ctx, user.ID, book, financecore.AccountInput{Name: "现金", Type: "cash"})
	require.NoError(t, err)
	cats, err := repo.ListCategories(ctx, user.ID, book)
	require.NoError(t, err)
	start := time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)
	add := func(i int, kind, cat string, at time.Time) {
		key := fmt.Sprint(i)
		_, err := repo.CreateTransaction(ctx, user.ID, book, key, key, financecore.TransactionInput{Merchant: "测试", Kind: kind, AmountFen: 100, SourceAccountID: account.ID, CategoryID: cat, OccurredAt: at})
		require.NoError(t, err)
	}
	for i := 0; i < 50; i++ {
		add(i, "expense", cats[0].PublicID, start)
	}
	add(50, "refund", cats[0].PublicID, start.Add(time.Hour))
	other, err := repo.CreateCategory(ctx, user.ID, book, financecore.CategoryInput{Name: "额外支出", Kind: "expense"})
	require.NoError(t, err)
	add(51, "expense", other.PublicID, start.Add(2*time.Hour))
	add(52, "expense", cats[0].PublicID, start.AddDate(0, 0, 31))
	add(53, "expense", cats[0].PublicID, start.Add(-time.Second))
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(NewService(repo)), func(h http.Handler) http.Handler { return h })
	load := func(id uint, b, query string, status int) TransactionList {
		req := httptest.NewRequest(http.MethodGet, "/books/"+b+"/transactions?"+query, nil)
		if id != 0 {
			req = req.WithContext(auth.WithAccountID(ctx, id))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, status, w.Code, w.Body.String())
		var data struct{ Data TransactionList }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &data))
		return data.Data
	}
	load(0, book, "", 401)
	load(user.ID, book, "month=2026-13", 400)
	query := "month=2026-12&categoryId=" + cats[0].PublicID
	page := load(user.ID, book, query, 200)
	require.Len(t, page.Items, 50)
	require.NotEmpty(t, page.NextCursor)
	require.Equal(t, int64(4900), page.Summary.SpentFen)
	cursor := "&cursor=" + page.NextCursor
	last := load(user.ID, book, query+cursor, 200)
	require.Len(t, last.Items, 1)
	require.Empty(t, last.NextCursor)
	require.Equal(t, page.Summary, last.Summary)
	for _, v := range page.Items {
		require.NotEqual(t, v.ID, last.Items[0].ID)
	}
	load(user.ID, "other", query+cursor, 400)
	load(user.ID, book, "month=2026-11&categoryId="+cats[0].PublicID+cursor, 400)
	load(user.ID, book, "month=2026-12"+cursor, 400)
	legacy := load(user.ID, book, "category="+url.QueryEscape(other.Name), 200)
	require.Len(t, legacy.Items, 1)
	require.Equal(t, other.PublicID, legacy.Items[0].CategoryID)
}
