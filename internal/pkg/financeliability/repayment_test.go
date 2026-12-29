package financeliability

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/mingzhang/auth"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/stretchr/testify/require"
)

func TestRepaymentEndpoint(t *testing.T) {
	ctx := t.Context()
	db, err := database.Open(ctx, config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "repayment.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	defer func() { require.NoError(t, db.SQLCloser()) }()
	require.NoError(t, db.Migrate(ctx, "up"))
	repo := financecore.New(db.Gorm)
	user, err := repo.FindOrCreateDevUser(ctx, "payment-user", "测试")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	book := books[0].PublicID
	source, err := repo.CreateAccount(ctx, user.ID, book, financecore.AccountInput{Name: "现金", Type: "cash"})
	require.NoError(t, err)
	credit, err := repo.CreateAccount(ctx, user.ID, book, financecore.AccountInput{Name: "信用卡", Type: "credit"})
	require.NoError(t, err)
	st, err := repo.SaveStatement(ctx, user.ID, book, financecore.StatementInput{AccountID: credit.ID, TotalFen: 1000, Period: "2026-12", DueAt: time.Now().UTC()})
	require.NoError(t, err)
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(NewService(repo)), func(h http.Handler) http.Handler { return h })
	post := func(id uint, key, body string, status int) StatementResponse {
		req := httptest.NewRequest(http.MethodPost, "/books/"+book+"/statements/"+st.PublicID+"/repayments", strings.NewReader(body))
		if id > 0 {
			req = req.WithContext(auth.WithAccountID(ctx, id))
		}
		req.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, status, w.Code, w.Body.String())
		var data struct{ Data StatementResponse }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &data))
		return data.Data
	}
	body := fmt.Sprintf(`{"sourceAccountId":"%s","amountFen":400,"occurredAt":"2026-12-01T00:00:00Z","version":1}`, source.ID)
	post(0, "payment", body, 401)
	post(user.ID, "payment", "{", 400)
	post(user.ID, "", body, 400)
	post(user.ID, "payment", strings.Replace(body, source.ID, credit.ID, 1), 400)
	first := post(user.ID, "payment", body, 200)
	require.Equal(t, credit.ID, first.CardID)
	require.NotEmpty(t, first.TransactionID)
	require.Equal(t, int64(2), first.Version)
	require.Equal(t, first, post(user.ID, "payment", body, 200))
	post(user.ID, "other", body, 409)
	legacy := post(user.ID, "", `{"amountFen":600,"occurredAt":"2026-12-02T00:00:00Z"}`, 200)
	require.Equal(t, "paid", legacy.Status)
	require.NotEmpty(t, legacy.TransactionID)
}
