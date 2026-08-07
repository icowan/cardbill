package financeimportstate

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRepositoryPersistsAcrossInstancesAndRestrictsImportKind(t *testing.T) {
	db := newStateTestDB(t)
	first := New(db)
	payload := []byte(`{"phase":"processing","mapping":{"occurredAt":"A"}}`)
	require.NoError(t, first.Save(context.Background(), 1, "book-a", "job-import", State{BookID: 1, Payload: payload}))

	second := New(db)
	recovered, err := second.Load(context.Background(), 1, "book-a", "job-import")
	require.NoError(t, err)
	require.Equal(t, uint(1), recovered.BookID)
	require.Equal(t, payload, recovered.Payload)

	_, err = second.Load(context.Background(), 2, "book-a", "job-import")
	require.ErrorIs(t, err, ErrNotFound)
	require.Error(t, second.Save(context.Background(), 2, "book-a", "job-import", State{BookID: 1, Payload: payload}))

	_, err = second.Load(context.Background(), 1, "book-a", "job-recognition")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = second.Load(context.Background(), 3, "book-a", "job-import")
	require.ErrorIs(t, err, ErrForbidden)

	require.NoError(t, db.Exec("DELETE FROM finance_ingestion_jobs WHERE public_id = ?", "job-import").Error)
	var count int64
	require.NoError(t, db.Table("finance_import_job_states").Where("job_public_id = ?", "job-import").Count(&count).Error)
	require.Zero(t, count)
}

func TestRepositoryRejectsOversizedPayload(t *testing.T) {
	db := newStateTestDB(t)
	repository := New(db)
	value, err := json.Marshal(map[string]string{"value": strings.Repeat("x", MaxPayloadBytes)})
	require.NoError(t, err)
	require.Greater(t, len(value), MaxPayloadBytes)
	err = repository.Save(context.Background(), 1, "book-a", "job-import", State{BookID: 1, Payload: value})
	require.ErrorIs(t, err, ErrValidation)
}

func newStateTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "finance-import-state.db")+"?_pragma=foreign_keys(1)"), &gorm.Config{})
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, closeErr := db.DB()
		if closeErr == nil {
			_ = sqlDB.Close()
		}
	})
	statements := []string{
		"CREATE TABLE finance_users (id INTEGER PRIMARY KEY)",
		"CREATE TABLE finance_books (id INTEGER PRIMARY KEY, public_id TEXT NOT NULL UNIQUE)",
		"CREATE TABLE finance_book_members (id INTEGER PRIMARY KEY AUTOINCREMENT, book_id INTEGER NOT NULL, account_id INTEGER NOT NULL, role TEXT NOT NULL)",
		"CREATE TABLE finance_ingestion_jobs (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, account_id INTEGER NOT NULL, book_id INTEGER NOT NULL, kind TEXT NOT NULL)",
		"CREATE TABLE finance_import_job_states (id INTEGER PRIMARY KEY AUTOINCREMENT, account_id INTEGER NOT NULL, book_id INTEGER NOT NULL, job_public_id TEXT NOT NULL REFERENCES finance_ingestion_jobs(public_id) ON DELETE CASCADE, payload_json TEXT NOT NULL, created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, UNIQUE(account_id,book_id,job_public_id))",
	}
	for _, statement := range statements {
		require.NoError(t, db.Exec(statement).Error)
	}
	for _, id := range []uint{1, 2, 3} {
		require.NoError(t, db.Exec("INSERT INTO finance_users(id) VALUES (?)", id).Error)
	}
	require.NoError(t, db.Exec("INSERT INTO finance_books(id,public_id) VALUES (1,'book-a')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_book_members(book_id,account_id,role) VALUES (1,1,'owner'),(1,2,'viewer')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_ingestion_jobs(public_id,account_id,book_id,kind) VALUES ('job-import',1,1,'import'),('job-recognition',1,1,'recognition')").Error)
	return db
}
