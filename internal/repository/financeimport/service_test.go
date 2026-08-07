package financeimport

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRepositoryFindDuplicateIsLedgerAndUserScoped(t *testing.T) {
	db := newDuplicateTestDB(t)
	repository := New(db)
	occurredAt := time.Date(2026, 8, 5, 8, 0, 0, 0, time.UTC)
	insertTransaction(t, db, "existing-book-a", 1, "book-a", "Coffee, Shop", "Breakfast", 1200, occurredAt, nil)
	deletedAt := occurredAt.Add(time.Hour)
	insertTransaction(t, db, "deleted-book-a", 1, "book-a", "Coffee Shop", "Breakfast", 1200, occurredAt, &deletedAt)
	insertTransaction(t, db, "same-text-book-b", 2, "book-b", "Coffee Shop", "Breakfast", 1200, occurredAt, nil)
	insertTransaction(t, db, "different-amount", 1, "book-a", "Coffee Shop", "Breakfast", 1201, occurredAt, nil)
	insertTransaction(t, db, "different-description", 1, "book-a", "Tea Shop", "Breakfast", 1200, occurredAt, nil)
	insertTransaction(t, db, "different-time", 1, "book-a", "Coffee Shop", "Breakfast", 1200, occurredAt.Add(48*time.Hour), nil)

	duplicate, err := repository.FindDuplicate(context.Background(), DuplicateRequest{
		AccountID:   1,
		BookID:      "book-a",
		AmountFen:   1200,
		OccurredAt:  occurredAt.Add(30 * time.Minute),
		Description: "coffee shop breakfast",
	})
	require.NoError(t, err)
	require.Equal(t, "existing-book-a", duplicate)

	duplicate, err = repository.FindDuplicate(context.Background(), DuplicateRequest{
		AccountID:   1,
		BookID:      "book-b",
		AmountFen:   1200,
		OccurredAt:  occurredAt,
		Description: "coffee shop breakfast",
	})
	require.NoError(t, err)
	require.Equal(t, "same-text-book-b", duplicate)

	_, err = repository.FindDuplicate(context.Background(), DuplicateRequest{
		AccountID:   2,
		BookID:      "book-a",
		AmountFen:   1200,
		OccurredAt:  occurredAt,
		Description: "coffee shop breakfast",
	})
	require.ErrorIs(t, err, ErrForbidden)
}

func TestRepositoryFindDuplicateValidatesRequest(t *testing.T) {
	db := newDuplicateTestDB(t)
	repository := New(db)
	_, err := repository.FindDuplicate(context.Background(), DuplicateRequest{AccountID: 1, BookID: "book-a"})
	require.ErrorIs(t, err, ErrValidation)
}

func newDuplicateTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "finance-import.db")+"?_pragma=foreign_keys(1)"), &gorm.Config{})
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
		"CREATE TABLE finance_transactions (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL, merchant TEXT NOT NULL, note TEXT NOT NULL, amount_fen INTEGER NOT NULL, occurred_at DATETIME NOT NULL, deleted_at DATETIME)",
	}
	for _, statement := range statements {
		require.NoError(t, db.Exec(statement).Error)
	}
	for _, id := range []uint{1, 2} {
		require.NoError(t, db.Exec("INSERT INTO finance_users(id) VALUES (?)", id).Error)
	}
	require.NoError(t, db.Exec("INSERT INTO finance_books(id,public_id) VALUES (1,'book-a'),(2,'book-b')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_book_members(book_id,account_id,role) VALUES (1,1,'owner'),(2,1,'owner')").Error)
	return db
}

func insertTransaction(t *testing.T, db *gorm.DB, publicID string, bookID uint, bookPublicID, merchant, note string, amount int64, occurredAt time.Time, deletedAt *time.Time) {
	t.Helper()
	require.Equal(t, map[uint]string{1: "book-a", 2: "book-b"}[bookID], bookPublicID)
	require.NoError(t, db.Exec("INSERT INTO finance_transactions(public_id,book_id,merchant,note,amount_fen,occurred_at,deleted_at) VALUES (?,?,?,?,?,?,?)", publicID, bookID, merchant, note, amount, occurredAt, deletedAt).Error)
}
