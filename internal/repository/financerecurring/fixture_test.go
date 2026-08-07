package financerecurring

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/stretchr/testify/require"
)

type recurringFixture struct {
	db       *database.DB
	core     financecore.Repository
	repo     Repository
	owner    uint
	editor   uint
	viewer   uint
	book     model.FinanceBook
	account  *financecore.AccountBalance
	expense  model.FinanceCategory
	income   model.FinanceCategory
	otherCat model.FinanceCategory
}

func newRecurringFixture(t *testing.T, maxConnections int) *recurringFixture {
	t.Helper()
	if maxConnections < 1 {
		maxConnections = 1
	}
	ctx := context.Background()
	db, err := database.Open(ctx, config.Database{
		Driver:             "sqlite",
		SQLitePath:         filepath.Join(t.TempDir(), "finance.db"),
		MaxOpenConnections: maxConnections,
		MaxIdleConnections: maxConnections,
		ConnectionLifetime: time.Minute,
	})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(ctx, "up"))
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })

	core := financecore.New(db.Gorm)
	owner, err := core.FindOrCreateDevUser(ctx, "recurring-owner-"+uuid.NewString(), "规则所有者")
	require.NoError(t, err)
	books, err := core.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)

	account, err := core.CreateAccount(ctx, owner.ID, books[0].PublicID, financecore.AccountInput{
		Name:              "周期账户",
		Type:              "debit",
		OpeningBalanceFen: 100000,
	})
	require.NoError(t, err)
	categories, err := core.ListCategories(ctx, owner.ID, books[0].PublicID)
	require.NoError(t, err)
	var expense, income, other model.FinanceCategory
	for _, category := range categories {
		switch {
		case category.Kind == "expense" && expense.ID == 0:
			expense = category
		case category.Kind == "income" && income.ID == 0:
			income = category
		case category.Kind == "expense" && other.ID == 0:
			other = category
		}
	}
	require.NotZero(t, expense.ID)
	require.NotZero(t, income.ID)
	require.NotZero(t, other.ID)

	editor, err := core.FindOrCreateDevUser(ctx, "recurring-editor-"+uuid.NewString(), "规则编辑者")
	require.NoError(t, err)
	viewer, err := core.FindOrCreateDevUser(ctx, "recurring-viewer-"+uuid.NewString(), "规则查看者")
	require.NoError(t, err)
	addRecurringMember(t, db, books[0].ID, editor.ID, "editor")
	addRecurringMember(t, db, books[0].ID, viewer.ID, "viewer")

	return &recurringFixture{
		db: db, core: core, repo: New(db.Gorm), owner: owner.ID, editor: editor.ID, viewer: viewer.ID,
		book: books[0], account: account, expense: expense, income: income, otherCat: other,
	}
}

func addRecurringMember(t *testing.T, db *database.DB, bookID, accountID uint, role string) {
	t.Helper()
	now := time.Now().UTC()
	require.NoError(t, db.Gorm.Create(&model.FinanceBookMember{
		PublicID: uuid.NewString(), BookID: bookID, AccountID: accountID, Role: role, CreatedAt: now, UpdatedAt: now,
	}).Error)
}

func recurringRuleInput(f *recurringFixture, start string) RecurringRuleInput {
	return RecurringRuleInput{
		Kind: "expense", Frequency: "daily", Interval: 1, LocalTime: "09:00", Merchant: "周期商户",
		AmountFen: 1200, AccountID: f.account.ID, CategoryID: f.expense.PublicID, StartDate: start, Enabled: true,
	}
}
