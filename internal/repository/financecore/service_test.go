package financecore

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func testRepository(t *testing.T) Repository {
	t.Helper()
	db, err := database.Open(context.Background(), config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "finance.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(context.Background(), "up"))
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	return New(db.Gorm)
}

func seedLedger(t *testing.T, repo Repository) (uint, string, AccountBalance, AccountBalance, model.FinanceCategory) {
	t.Helper()
	ctx := context.Background()
	user, err := repo.FindOrCreateDevUser(ctx, "test-user", "测试用户")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	cash, err := repo.CreateAccount(ctx, user.ID, books[0].PublicID, AccountInput{Name: "储蓄卡", Type: "debit", OpeningBalanceFen: 100000})
	require.NoError(t, err)
	credit, err := repo.CreateAccount(ctx, user.ID, books[0].PublicID, AccountInput{Name: "信用卡", Type: "credit"})
	require.NoError(t, err)
	categories, err := repo.ListCategories(ctx, user.ID, books[0].PublicID)
	require.NoError(t, err)
	return user.ID, books[0].PublicID, *cash, *credit, categories[0]
}

func TestRefreshTokenReuseRevokesFamily(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	user, err := repo.FindOrCreateDevUser(ctx, "refresh-user", "刷新用户")
	require.NoError(t, err)
	now := time.Now().UTC()
	require.NoError(t, repo.CreateRefreshToken(ctx, &model.FinanceRefreshToken{UserID: user.ID, FamilyID: "family-1", Generation: 1, TokenHash: "old", Status: "active", ExpiresAt: now.Add(time.Hour), CreatedAt: now}))
	next, err := repo.RotateRefreshToken(ctx, "old", "new", now.Add(time.Hour))
	require.NoError(t, err)
	require.Equal(t, 2, next.Generation)
	_, err = repo.RotateRefreshToken(ctx, "old", "attacker", now.Add(time.Hour))
	require.ErrorContains(t, err, "重用")
	_, err = repo.RotateRefreshToken(ctx, "new", "newer", now.Add(time.Hour))
	require.Error(t, err)
}

func TestTransactionIdempotencyAndCurrentPostingLifecycle(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	id, book, cash, _, category := seedLedger(t, repo)
	input := TransactionInput{Merchant: "午餐", Kind: "expense", AmountFen: 2560, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: time.Now().UTC()}
	created, err := repo.CreateTransaction(ctx, id, book, "key-1", "hash-1", input)
	require.NoError(t, err)
	require.Equal(t, cash.ID, created.SourceAccountID)
	require.Equal(t, category.PublicID, created.CategoryID)
	replayed, err := repo.CreateTransaction(ctx, id, book, "key-1", "hash-1", input)
	require.NoError(t, err)
	require.Equal(t, created.ID, replayed.ID)
	db := repo.(*repository).db
	var snapshot string
	require.NoError(t, db.Raw("SELECT snapshot_json FROM finance_transaction_versions WHERE transaction_id=(SELECT id FROM finance_transactions WHERE public_id=?) AND version=1", created.ID).Scan(&snapshot).Error)
	var snapshotValue map[string]any
	require.NoError(t, json.Unmarshal([]byte(snapshot), &snapshotValue))
	require.Equal(t, created.ID, snapshotValue["PublicID"])
	var responseJSON string
	require.NoError(t, db.Raw("SELECT response_json FROM finance_idempotency_records WHERE account_id=? AND key=?", id, "key-1").Scan(&responseJSON).Error)
	var replayedResponse TransactionDTO
	require.NoError(t, json.Unmarshal([]byte(responseJSON), &replayedResponse))
	require.Equal(t, created.ID, replayedResponse.ID)
	require.Equal(t, created.AmountFen, replayedResponse.AmountFen)
	var idempotency model.FinanceIdempotencyRecord
	require.NoError(t, db.Where("account_id=? AND key=?", id, "key-1").First(&idempotency).Error)
	require.Equal(t, "completed", idempotency.Status)
	_, err = repo.CreateTransaction(ctx, id, book, "key-1", "different", input)
	require.ErrorContains(t, err, "不同请求")
	accounts, err := repo.ListAccounts(ctx, id, book)
	require.NoError(t, err)
	require.Equal(t, int64(97440), accounts[0].BalanceFen)
	require.NoError(t, repo.DeleteTransaction(ctx, id, book, created.ID, created.Version))
	accounts, err = repo.ListAccounts(ctx, id, book)
	require.NoError(t, err)
	require.Equal(t, int64(100000), accounts[0].BalanceFen)
	trash, err := repo.ListDeletedTransactions(ctx, id, book)
	require.NoError(t, err)
	require.Len(t, trash, 1)
	require.Equal(t, int64(2), trash[0].Version)
	require.NotNil(t, trash[0].DeletedAt)
	_, err = repo.GetTransaction(ctx, id, book, created.ID)
	require.ErrorContains(t, err, "交易不存在")
	_, err = repo.RestoreTransaction(ctx, id, book, created.ID, created.Version)
	require.ErrorContains(t, err, "不可恢复或版本冲突")
	restored, err := repo.RestoreTransaction(ctx, id, book, created.ID, trash[0].Version)
	require.NoError(t, err)
	require.Equal(t, int64(3), restored.Version)
	accounts, err = repo.ListAccounts(ctx, id, book)
	require.NoError(t, err)
	require.Equal(t, int64(97440), accounts[0].BalanceFen)
}

func TestCategoryCreateAndBudgetUseCategoryPublicID(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	accountID, bookID, _, _, _ := seedLedger(t, repo)

	created, err := repo.CreateCategory(ctx, accountID, bookID, CategoryInput{Name: " 加油 ", Kind: "expense"})
	require.NoError(t, err)
	require.Equal(t, "加油", created.Name)
	require.Equal(t, "expense", created.Kind)

	reused, err := repo.CreateCategory(ctx, accountID, bookID, CategoryInput{Name: "加油", Kind: "expense"})
	require.NoError(t, err)
	require.Equal(t, created.PublicID, reused.PublicID)
	var categoryWrites sync.WaitGroup
	categoryErrors := make(chan error, 8)
	for range 8 {
		categoryWrites.Add(1)
		go func() {
			defer categoryWrites.Done()
			_, createErr := repo.CreateCategory(ctx, accountID, bookID, CategoryInput{Name: "加油", Kind: "expense"})
			categoryErrors <- createErr
		}()
	}
	categoryWrites.Wait()
	close(categoryErrors)
	for createErr := range categoryErrors {
		require.NoError(t, createErr)
	}

	budget, err := repo.SaveBudget(ctx, accountID, bookID, BudgetInput{CategoryID: created.PublicID, LimitFen: 40000, Period: "2026-08"})
	require.NoError(t, err)
	require.Equal(t, created.PublicID, budget.CategoryID)
	require.Equal(t, "加油", budget.Category)
	var budgetWrites sync.WaitGroup
	budgetErrors := make(chan error, 8)
	for range 8 {
		budgetWrites.Add(1)
		go func() {
			defer budgetWrites.Done()
			_, saveErr := repo.SaveBudget(ctx, accountID, bookID, BudgetInput{CategoryID: created.PublicID, LimitFen: 40000, Period: "2026-08"})
			budgetErrors <- saveErr
		}()
	}
	budgetWrites.Wait()
	close(budgetErrors)
	for saveErr := range budgetErrors {
		require.NoError(t, saveErr)
	}

	_, err = repo.CreateCategory(ctx, accountID, bookID, CategoryInput{Name: "无效", Kind: "transfer"})
	require.ErrorContains(t, err, "分类类型")
}

func TestTransactionTrashReadScopeAndRetention(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, book, cash, _, category := seedLedger(t, repo)
	created, err := repo.CreateTransaction(ctx, owner, book, "trash-scope", "trash-body", TransactionInput{Merchant: "回收站测试", Kind: "expense", AmountFen: 1200, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: time.Now().UTC()})
	require.NoError(t, err)
	require.NoError(t, repo.DeleteTransaction(ctx, owner, book, created.ID, created.Version))

	db := repo.(*repository).db
	viewer, err := repo.FindOrCreateDevUser(ctx, "trash-viewer", "回收站查看者")
	require.NoError(t, err)
	bookRow, err := repo.GetAuthorizedBook(ctx, owner, book)
	require.NoError(t, err)
	now := time.Now().UTC()
	require.NoError(t, db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: bookRow.ID, AccountID: viewer.ID, Role: "viewer", CreatedAt: now, UpdatedAt: now}).Error)
	visible, err := repo.ListDeletedTransactions(ctx, viewer.ID, book)
	require.NoError(t, err)
	require.Len(t, visible, 1)
	_, err = repo.RestoreTransaction(ctx, viewer.ID, book, created.ID, visible[0].Version)
	require.ErrorContains(t, err, "无权")

	var deleted model.FinanceTransaction
	require.NoError(t, db.Unscoped().Where("public_id=?", created.ID).First(&deleted).Error)
	old := time.Now().UTC().Add(-31 * 24 * time.Hour)
	require.NoError(t, db.Unscoped().Model(&deleted).Updates(map[string]any{"deleted_at": old, "updated_at": old}).Error)
	visible, err = repo.ListDeletedTransactions(ctx, owner, book)
	require.NoError(t, err)
	require.Empty(t, visible)
	_, err = repo.RestoreTransaction(ctx, owner, book, created.ID, deleted.Version)
	require.ErrorContains(t, err, "不可恢复或版本冲突")
}

func TestLiabilityCRUDUsesBookWriteCapabilities(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, err := repo.FindOrCreateDevUser(ctx, "liability-owner", "贷款所有者")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	book := books[0]
	due := time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC)
	created, err := repo.CreateLiability(ctx, owner.ID, book.PublicID, LiabilityInput{Name: "消费贷款", BalanceFen: 800000, MonthlyPaymentFen: 50000, NextDueAt: due})
	require.NoError(t, err)
	require.NotEmpty(t, created.PublicID)
	require.Equal(t, due, created.NextDueAt)

	name := "更新后的消费贷款"
	newPayment := int64(60000)
	updated, err := repo.UpdateLiability(ctx, owner.ID, book.PublicID, created.PublicID, LiabilityPatchInput{Name: &name, MonthlyPaymentFen: &newPayment})
	require.NoError(t, err)
	require.Equal(t, name, updated.Name)
	require.Equal(t, newPayment, updated.MonthlyPaymentFen)
	require.Equal(t, int64(800000), updated.BalanceFen)

	db := repo.(*repository).db
	editor, err := repo.FindOrCreateDevUser(ctx, "liability-editor", "贷款编辑者")
	require.NoError(t, err)
	viewer, err := repo.FindOrCreateDevUser(ctx, "liability-viewer", "贷款查看者")
	require.NoError(t, err)
	now := time.Now().UTC()
	require.NoError(t, db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: book.ID, AccountID: editor.ID, Role: "editor", CreatedAt: now, UpdatedAt: now}).Error)
	require.NoError(t, db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: book.ID, AccountID: viewer.ID, Role: "viewer", CreatedAt: now, UpdatedAt: now}).Error)
	_, err = repo.CreateLiability(ctx, editor.ID, book.PublicID, LiabilityInput{Name: "编辑者贷款", BalanceFen: 1, MonthlyPaymentFen: 1, NextDueAt: due})
	require.NoError(t, err)
	rows, err := repo.ListLiabilities(ctx, viewer.ID, book.PublicID)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	_, err = repo.CreateLiability(ctx, viewer.ID, book.PublicID, LiabilityInput{Name: "越权贷款", BalanceFen: 1, MonthlyPaymentFen: 1, NextDueAt: due})
	require.ErrorContains(t, err, "无权")
	_, err = repo.UpdateLiability(ctx, viewer.ID, book.PublicID, created.PublicID, LiabilityPatchInput{Name: &name})
	require.ErrorContains(t, err, "无权")
	require.ErrorContains(t, repo.DeleteLiability(ctx, viewer.ID, book.PublicID, created.PublicID), "无权")

	otherBook, err := repo.CreateBook(ctx, owner.ID, "另一个账本")
	require.NoError(t, err)
	_, err = repo.UpdateLiability(ctx, owner.ID, otherBook.PublicID, created.PublicID, LiabilityPatchInput{Name: &name})
	require.ErrorContains(t, err, "贷款不存在")
	require.NoError(t, repo.DeleteLiability(ctx, editor.ID, book.PublicID, created.PublicID))
	rows, err = repo.ListLiabilities(ctx, owner.ID, book.PublicID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
}

func TestAccountNetWorthRuleIsPersistedAndWriteScoped(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	id, book, cash, _, _ := seedLedger(t, repo)
	require.True(t, cash.IncludeInNetWorth)
	updated, err := repo.UpdateAccount(ctx, id, book, cash.ID, false)
	require.NoError(t, err)
	require.False(t, updated.IncludeInNetWorth)
	accounts, err := repo.ListAccounts(ctx, id, book)
	require.NoError(t, err)
	var listed AccountBalance
	for _, account := range accounts {
		if account.ID == cash.ID {
			listed = account
		}
	}
	require.Equal(t, cash.ID, listed.ID)
	require.False(t, listed.IncludeInNetWorth)

	viewer, err := repo.FindOrCreateDevUser(ctx, "account-rule-viewer", "Viewer")
	require.NoError(t, err)
	db := repo.(*repository).db
	bookRow, err := repo.GetAuthorizedBook(ctx, id, book)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: bookRow.ID, AccountID: viewer.ID, Role: "viewer", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}).Error)
	_, err = repo.UpdateAccount(ctx, viewer.ID, book, cash.ID, true)
	require.ErrorContains(t, err, "无权")

	otherBook, err := repo.CreateBook(ctx, id, "另一账本")
	require.NoError(t, err)
	_, err = repo.UpdateAccount(ctx, id, otherBook.PublicID, cash.ID, true)
	require.ErrorContains(t, err, "账户不存在")
}

func TestUpdateAccountDetailsCalibratesBalanceAndLocksTypeWithDependencies(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, book, cash, credit, category := seedLedger(t, repo)
	db := repo.(*repository).db

	newType := "loan"
	updatedCredit, err := repo.UpdateAccountDetails(ctx, owner, book, credit.ID, AccountPatchInput{Type: &newType})
	require.NoError(t, err)
	require.Equal(t, "loan", updatedCredit.Type)
	require.True(t, updatedCredit.TypeEditable)

	statementAccount, err := repo.CreateAccount(ctx, owner, book, AccountInput{Name: "账单锁定账户", Type: "credit"})
	require.NoError(t, err)
	_, err = repo.SaveStatement(ctx, owner, book, StatementInput{AccountID: statementAccount.ID, Period: "2026-08", DueAt: time.Now().UTC().AddDate(0, 0, 10), TotalFen: 1000})
	require.NoError(t, err)
	lockedType := "debit"
	_, err = repo.UpdateAccountDetails(ctx, owner, book, statementAccount.ID, AccountPatchInput{Type: &lockedType})
	require.ErrorContains(t, err, "不能更改类型")

	bookRow, err := repo.GetAuthorizedBook(ctx, owner, book)
	require.NoError(t, err)
	ruleAccount, err := repo.CreateAccount(ctx, owner, book, AccountInput{Name: "周期规则锁定账户", Type: "debit"})
	require.NoError(t, err)
	now := time.Now().UTC()
	require.NoError(t, db.Create(&types.FinanceRecurringRule{PublicID: newPublicID(), BookID: bookRow.ID, Kind: "expense", Frequency: "daily", IntervalCount: 1, LocalTime: "09:00:00", Timezone: bookRow.Timezone, Merchant: "周期账", AmountFen: 1, AccountID: ruleAccount.InternalID, CategoryID: category.ID, StartDate: now, Enabled: true, CreatedBy: owner, CreatedAt: now, UpdatedAt: now}).Error)
	ruleLockedType := "cash"
	_, err = repo.UpdateAccountDetails(ctx, owner, book, ruleAccount.ID, AccountPatchInput{Type: &ruleLockedType})
	require.ErrorContains(t, err, "不能更改类型")

	created, err := repo.CreateTransaction(ctx, owner, book, "account-detail-transaction", "account-detail-body", TransactionInput{Merchant: "午餐", Kind: "expense", AmountFen: 1000, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: time.Now().UTC()})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)
	var transactionCountBefore int64
	require.NoError(t, db.Model(&model.FinanceTransaction{}).Count(&transactionCountBefore).Error)

	name := "日常工资卡"
	institution := "招商银行"
	lastFour := "1234"
	aliases := []string{"招行工资卡", " 微信支付 "}
	targetBalance := int64(120000)
	include := false
	updated, err := repo.UpdateAccountDetails(ctx, owner, book, cash.ID, AccountPatchInput{Name: &name, Institution: &institution, LastFour: &lastFour, RecognitionAliases: &aliases, BalanceFen: &targetBalance, IncludeInNetWorth: &include})
	require.NoError(t, err)
	require.Equal(t, name, updated.Name)
	require.Equal(t, institution, updated.Institution)
	require.Equal(t, lastFour, updated.LastFour)
	require.Equal(t, []string{"招行工资卡", "微信支付"}, updated.RecognitionAliases)
	require.Equal(t, targetBalance, updated.BalanceFen)
	require.False(t, updated.IncludeInNetWorth)
	require.False(t, updated.TypeEditable)
	var transactionCountAfter int64
	require.NoError(t, db.Model(&model.FinanceTransaction{}).Count(&transactionCountAfter).Error)
	require.Equal(t, transactionCountBefore, transactionCountAfter, "余额校准不应创建交易")

	forbiddenType := "credit"
	rolledBackName := "不应保存"
	_, err = repo.UpdateAccountDetails(ctx, owner, book, cash.ID, AccountPatchInput{Name: &rolledBackName, Type: &forbiddenType})
	require.ErrorContains(t, err, "不能更改类型")
	accounts, err := repo.ListAccounts(ctx, owner, book)
	require.NoError(t, err)
	for _, listed := range accounts {
		if listed.ID == cash.ID {
			require.Equal(t, name, listed.Name, "类型冲突时同一补丁必须整体回滚")
		}
	}

	badAlias := []string{"银行卡 6225 8888 8888 8888"}
	_, err = repo.UpdateAccountDetails(ctx, owner, book, cash.ID, AccountPatchInput{RecognitionAliases: &badAlias})
	require.ErrorContains(t, err, "别名无效")

	viewer, err := repo.FindOrCreateDevUser(ctx, "account-detail-viewer", "Viewer")
	require.NoError(t, err)
	bookRow, err = repo.GetAuthorizedBook(ctx, owner, book)
	require.NoError(t, err)
	now = time.Now().UTC()
	require.NoError(t, db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: bookRow.ID, AccountID: viewer.ID, Role: "viewer", CreatedAt: now, UpdatedAt: now}).Error)
	_, err = repo.UpdateAccountDetails(ctx, viewer.ID, book, cash.ID, AccountPatchInput{Name: &name})
	require.ErrorContains(t, err, "无权")
}

func TestBudgetUpdateByPublicIDPreservesCategoryAndPeriod(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	accountID, bookID, _, _, _ := seedLedger(t, repo)
	first, err := repo.CreateCategory(ctx, accountID, bookID, CategoryInput{Name: "餐饮预算", Kind: "expense"})
	require.NoError(t, err)
	second, err := repo.CreateCategory(ctx, accountID, bookID, CategoryInput{Name: "交通预算", Kind: "expense"})
	require.NoError(t, err)
	created, err := repo.SaveBudget(ctx, accountID, bookID, BudgetInput{CategoryID: first.PublicID, LimitFen: 50000, Period: "2026-08"})
	require.NoError(t, err)

	updated, err := repo.SaveBudget(ctx, accountID, bookID, BudgetInput{ID: created.ID, CategoryID: first.PublicID, LimitFen: 65000, Period: "2026-08"})
	require.NoError(t, err)
	require.Equal(t, created.ID, updated.ID)
	require.Equal(t, first.PublicID, updated.CategoryID)
	require.Equal(t, "2026-08", updated.Period)
	require.Equal(t, int64(65000), updated.LimitFen)

	_, err = repo.SaveBudget(ctx, accountID, bookID, BudgetInput{ID: created.ID, CategoryID: second.PublicID, LimitFen: 70000, Period: "2026-08"})
	require.ErrorContains(t, err, "分类不可修改")
	_, err = repo.SaveBudget(ctx, accountID, bookID, BudgetInput{ID: created.ID, CategoryID: first.PublicID, LimitFen: 70000, Period: "2026-09"})
	require.ErrorContains(t, err, "月份不可修改")
	_, err = repo.SaveBudget(ctx, accountID, bookID, BudgetInput{ID: "missing-budget", LimitFen: 1})
	require.ErrorContains(t, err, "预算不存在")
	_, err = repo.SaveBudget(ctx, accountID, bookID, BudgetInput{CategoryID: first.PublicID, LimitFen: 1, Period: "2026-13"})
	require.ErrorContains(t, err, "周期无效")

	viewer, err := repo.FindOrCreateDevUser(ctx, "budget-update-viewer", "Viewer")
	require.NoError(t, err)
	bookRow, err := repo.GetAuthorizedBook(ctx, accountID, bookID)
	require.NoError(t, err)
	now := time.Now().UTC()
	require.NoError(t, repo.(*repository).db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: bookRow.ID, AccountID: viewer.ID, Role: "viewer", CreatedAt: now, UpdatedAt: now}).Error)
	_, err = repo.SaveBudget(ctx, viewer.ID, bookID, BudgetInput{ID: created.ID, LimitFen: 1})
	require.ErrorContains(t, err, "无权")

	rows, err := repo.ListBudgets(ctx, accountID, bookID)
	require.NoError(t, err)
	for _, row := range rows {
		if row.ID == created.ID {
			require.Equal(t, int64(65000), row.LimitFen)
			require.Equal(t, first.PublicID, row.CategoryID)
			require.Equal(t, "2026-08", row.Period)
		}
	}
}

func TestSavingsGoalUpdatePersistsExplicitZeroAndReportsNotFound(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	accountID, bookID, _, _, _ := seedLedger(t, repo)
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	created, err := repo.SaveGoal(ctx, accountID, bookID, GoalInput{Name: "旅行", TargetFen: 100000, SavedFen: 25000, DueAt: due})
	require.NoError(t, err)

	updated, err := repo.SaveGoal(ctx, accountID, bookID, GoalInput{ID: created.PublicID, Name: "旅行基金", TargetFen: 120000, SavedFen: 0, DueAt: due.AddDate(0, 1, 0)})
	require.NoError(t, err)
	require.Equal(t, "旅行基金", updated.Name)
	require.Equal(t, int64(120000), updated.TargetFen)
	require.Zero(t, updated.SavedFen)
	require.Equal(t, due.AddDate(0, 1, 0), updated.DueAt)

	_, err = repo.SaveGoal(ctx, accountID, bookID, GoalInput{ID: "missing-goal", Name: "不存在", TargetFen: 1, SavedFen: 0, DueAt: due})
	require.ErrorContains(t, err, "储蓄目标不存在")
}

func TestCrossBookAuthorization(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, err := repo.FindOrCreateDevUser(ctx, "owner", "Owner")
	require.NoError(t, err)
	other, err := repo.FindOrCreateDevUser(ctx, "other", "Other")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	_, err = repo.GetAuthorizedBook(ctx, other.ID, books[0].PublicID)
	require.ErrorContains(t, err, "无权")
}

func TestBookMembershipReadWriteCapabilities(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, err := repo.FindOrCreateDevUser(ctx, "membership-owner", "Owner")
	require.NoError(t, err)
	member, err := repo.FindOrCreateDevUser(ctx, "membership-member", "Member")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	book := books[0]
	db := repo.(*repository).db
	require.NoError(t, db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: book.ID, AccountID: member.ID, Role: "viewer", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}).Error)
	books, err = repo.ListBooks(ctx, member.ID)
	require.NoError(t, err)
	require.Len(t, books, 2)
	var shared model.FinanceBook
	for _, candidate := range books {
		if candidate.PublicID == book.PublicID {
			shared = candidate
		}
	}
	require.Equal(t, "viewer", shared.Role)
	_, err = repo.GetAuthorizedBook(ctx, member.ID, book.PublicID)
	require.NoError(t, err)
	_, err = repo.CreateAccount(ctx, member.ID, book.PublicID, AccountInput{Name: "不可写", Type: "cash"})
	require.ErrorContains(t, err, "无权")
	var sharedMember model.FinanceBookMember
	require.NoError(t, db.Where("book_id=? AND account_id=?", book.ID, member.ID).First(&sharedMember).Error)
	require.NoError(t, repo.RemoveBookMember(ctx, owner.ID, book.PublicID, sharedMember.PublicID))
	require.NoError(t, repo.RemoveBookMember(ctx, owner.ID, book.PublicID, sharedMember.PublicID))
}

func TestListBookMembersReturnsOwnerAndAllowsReadersOnly(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, err := repo.FindOrCreateDevUser(ctx, "list-owner", "Owner")
	require.NoError(t, err)
	reader, err := repo.FindOrCreateDevUser(ctx, "list-reader", "Reader")
	require.NoError(t, err)
	outside, err := repo.FindOrCreateDevUser(ctx, "list-outside", "Outside")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	book := books[0]
	db := repo.(*repository).db
	require.NoError(t, db.Create(&model.FinanceBookMember{PublicID: newPublicID(), BookID: book.ID, AccountID: reader.ID, Role: "viewer", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}).Error)

	ownerMembers, err := repo.ListBookMembers(ctx, owner.ID, book.PublicID)
	require.NoError(t, err)
	require.Len(t, ownerMembers, 2)
	require.Equal(t, "owner", ownerMembers[0].Role)
	require.Equal(t, owner.PublicID, ownerMembers[0].AccountID)

	readerMembers, err := repo.ListBookMembers(ctx, reader.ID, book.PublicID)
	require.NoError(t, err)
	require.Len(t, readerMembers, 2)
	require.Equal(t, "viewer", readerMembers[1].Role)

	_, err = repo.ListBookMembers(ctx, outside.ID, book.PublicID)
	require.ErrorContains(t, err, "无权")
}

func TestListBookMembersDoesNotCreateMissingOwnerOnRead(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, err := repo.FindOrCreateDevUser(ctx, "missing-owner", "Owner")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	book := books[0]
	db := repo.(*repository).db
	require.NoError(t, db.Where("book_id=? AND account_id=?", book.ID, owner.ID).Delete(&model.FinanceBookMember{}).Error)

	_, err = repo.ListBookMembers(ctx, owner.ID, book.PublicID)
	require.ErrorContains(t, err, "无权")
	var count int64
	require.NoError(t, db.Model(&model.FinanceBookMember{}).Where("book_id=? AND account_id=?", book.ID, owner.ID).Count(&count).Error)
	require.Zero(t, count)
}

func TestNotificationPreferencesWithoutRecordAreDisabled(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	user, err := repo.FindOrCreateDevUser(ctx, "notification-empty", "提醒用户")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)

	preferences, err := repo.GetNotificationPreferences(ctx, user.ID, books[0].PublicID)
	require.NoError(t, err)
	require.False(t, preferences.WeeklyReportReminder)
	require.False(t, preferences.CardDueReminder)
	require.Empty(t, preferences.Subscriptions)
}

func TestRecordNotificationSubscriptionsReturnsPersistedAuthorizationState(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	user, err := repo.FindOrCreateDevUser(ctx, "notification-authorized", "提醒用户")
	require.NoError(t, err)

	rows, err := repo.RecordNotificationSubscriptions(ctx, user.ID, map[string]string{"weekly_report": "accept"}, map[string]string{"weekly_report": "one_time"})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "authorized", rows[0].State)
	require.Equal(t, 1, rows[0].AvailableGrants)
	require.False(t, rows[0].RequiresAuthorization)
}

func TestOnboardingIsTransactionalAndIdempotent(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	consentedAt := time.Now().UTC()
	user, err := repo.FindOrCreateWechatUser(ctx, "openid-onboarding", "新用户", "2026-08-04", "ciphertext", "v1", &consentedAt)
	require.NoError(t, err)
	input := OnboardingInput{PrimaryGoal: "control_spending", BookName: "我们的小家", BookKind: "family", MonthlyIncomeFen: 2000000, MonthlyFixedCostsFen: 800000, MonthlyGoalFen: 300000, Accounts: []AccountInput{{Name: "工资卡", Type: "debit", OpeningBalanceFen: 100000}}, WeeklyReportReminder: true, SubscriptionDecisions: map[string]string{"weekly_report": "accept"}, SubscriptionModes: map[string]string{"weekly_report": "one_time"}}
	created, err := repo.CompleteOnboarding(ctx, user.ID, "onboarding-key", "body-hash", "2026-08-04", input)
	require.NoError(t, err)
	require.Equal(t, "family", created.BookKind)
	require.Len(t, created.Accounts, 1)
	replayed, err := repo.CompleteOnboarding(ctx, user.ID, "onboarding-key", "body-hash", "2026-08-04", input)
	require.NoError(t, err)
	require.Equal(t, created.BookID, replayed.BookID)
	_, err = repo.CompleteOnboarding(ctx, user.ID, "onboarding-key", "different-body", "2026-08-04", input)
	require.ErrorContains(t, err, "不同请求")
	user, err = repo.GetUser(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, "active", user.Status)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	var preference model.FinanceNotificationPreference
	require.NoError(t, repo.(*repository).db.Where("account_id=?", user.ID).First(&preference).Error)
	require.True(t, preference.WeeklyReportReminder)
}

func TestOnboardingPersistsSubscriptionAwaitingAuthorization(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	consentedAt := time.Now().UTC()
	user, err := repo.FindOrCreateWechatUser(ctx, "openid-onboarding-awaiting-authorization", "新用户", "2026-08-04", "ciphertext", "v1", &consentedAt)
	require.NoError(t, err)
	input := OnboardingInput{
		PrimaryGoal:       "control_spending",
		BookName:          "个人账本",
		BookKind:          "personal",
		SubscriptionModes: map[string]string{"weekly_report": "one_time"},
	}

	_, err = repo.CompleteOnboarding(ctx, user.ID, "onboarding-awaiting-authorization", "body-hash", "2026-08-04", input)
	require.NoError(t, err)
	var subscription model.FinanceNotificationSubscription
	require.NoError(t, repo.(*repository).db.Where("account_id=? AND template_code=?", user.ID, "weekly_report").First(&subscription).Error)
	require.Equal(t, "requires_authorization", subscription.State)
	require.True(t, subscription.RequiresAuthorization)
}

func TestInvitationAcceptanceAddsMember(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	owner, err := repo.FindOrCreateDevUser(ctx, "invitation-owner", "Owner")
	require.NoError(t, err)
	member, err := repo.FindOrCreateWechatUser(ctx, "openid-invited", "Invited", "2026-08-04", "ciphertext", "v1", ptrTime(time.Now().UTC()))
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	invitation, err := repo.CreateBookInvitation(ctx, owner.ID, books[0].PublicID, "viewer")
	require.NoError(t, err)
	preview, err := repo.PreviewInvitation(ctx, member.ID, invitation.Token)
	require.NoError(t, err)
	require.Equal(t, books[0].PublicID, preview.BookID)
	accepted, err := repo.AcceptInvitation(ctx, member.ID, invitation.Token)
	require.NoError(t, err)
	require.Equal(t, "viewer", accepted.Role)
	shared, err := repo.ListBookMembers(ctx, member.ID, books[0].PublicID)
	require.NoError(t, err)
	require.Len(t, shared, 2)
}

func TestNotificationDeliveryLeaseAndGrantLifecycle(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	user, err := repo.FindOrCreateDevUser(ctx, "notification-user", "提醒用户")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	location, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	now := time.Date(2026, 8, 9, 19, 0, 0, 0, location).UTC()
	db := repo.(*repository).db
	require.NoError(t, db.Model(&model.FinanceWechatIdentity{}).Where("user_id=?", user.ID).Updates(map[string]any{"openid_hash": identityHash("notification-openid"), "openid_ciphertext": "ciphertext", "openid_key_version": "v1"}).Error)
	require.NoError(t, db.Create(&model.FinanceNotificationPreference{BookID: books[0].ID, AccountID: user.ID, WeeklyReportReminder: true, CreatedAt: now, UpdatedAt: now}).Error)
	require.NoError(t, db.Create(&model.FinanceNotificationSubscription{AccountID: user.ID, TemplateCode: "weekly_report", Mode: "one_time", State: "authorized", AvailableGrants: 1, RequiresAuthorization: false, CreatedAt: now, UpdatedAt: now}).Error)
	require.NoError(t, repo.ScheduleNotificationDeliveries(ctx, now))
	require.NoError(t, repo.ScheduleNotificationDeliveries(ctx, now.Add(time.Minute)))
	rows, err := repo.LeaseNotificationDeliveries(ctx, "worker-1", now.Add(time.Minute), now.Add(2*time.Minute), 1)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	target, err := repo.GetNotificationDispatchTarget(ctx, rows[0].ID)
	require.NoError(t, err)
	require.Equal(t, "ciphertext", target.OpenIDCiphertext)
	require.NoError(t, repo.FinishNotificationDelivery(ctx, rows[0].ID, "worker-1", "sent", "", nil))
	var delivery model.FinanceNotificationDelivery
	require.NoError(t, db.First(&delivery, rows[0].ID).Error)
	require.Equal(t, "sent", delivery.Status)
	var subscription model.FinanceNotificationSubscription
	require.NoError(t, db.Where("account_id=? AND template_code=?", user.ID, "weekly_report").First(&subscription).Error)
	require.Equal(t, 0, subscription.AvailableGrants)
	require.True(t, subscription.RequiresAuthorization)
}

func TestOnboardingRequiresAuthorizationForEnabledReminder(t *testing.T) {
	err := validateOnboardingInput(OnboardingInput{
		PrimaryGoal:          "control_spending",
		BookName:             "我的明账",
		BookKind:             "personal",
		WeeklyReportReminder: true,
		SubscriptionModes:    map[string]string{"weekly_report": "one_time"},
	})
	require.ErrorContains(t, err, "请先授权")
}

func TestNotificationScheduleUsesLocalWindows(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	weekStart, weeklyAt, weeklyUntil := weeklyNotificationWindow(time.Date(2026, 8, 4, 12, 0, 0, 0, location))
	require.Equal(t, "2026-08-03", weekStart)
	require.Equal(t, time.Date(2026, 8, 9, 18, 0, 0, 0, location).UTC(), weeklyAt)
	require.Equal(t, weeklyAt.Add(24*time.Hour), weeklyUntil)
	require.Equal(t, time.Date(2026, 8, 6, 9, 0, 0, 0, location).UTC(), cardNotificationAt(time.Date(2026, 8, 9, 15, 0, 0, 0, location)))
}

func ptrTime(value time.Time) *time.Time { return &value }

func TestJournalBalanceBuilder(t *testing.T) {
	src := model.FinanceAccount{ID: 1}
	dst := &model.FinanceAccount{ID: 2}
	category := &model.FinanceCategory{ID: 3}
	cases := []TransactionInput{{Kind: "expense", AmountFen: 1}, {Kind: "income", AmountFen: 2}, {Kind: "transfer", AmountFen: 3}, {Kind: "repayment", AmountFen: 4}, {Kind: "refund", AmountFen: 5}}
	for _, input := range cases {
		lines, err := buildLines(1, src, dst, category, input)
		require.NoError(t, err)
		require.NoError(t, ensureBalanced(lines))
	}
	require.Error(t, ensureBalanced([]model.FinanceJournalLine{
		{EntryID: 1, AccountID: ptrUint(1), Side: "debit", AmountFen: 2},
		{EntryID: 1, CategoryID: ptrUint(3), Side: "credit", AmountFen: 1},
	}))
}

func TestRefundRestoresAccountAndOffsetsBudgetAndReport(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	accountID, bookID, cash, _, category := seedLedger(t, repo)
	now := time.Date(2026, 8, 12, 12, 0, 0, 0, time.UTC)
	_, err := repo.SaveBudget(ctx, accountID, bookID, BudgetInput{CategoryID: category.PublicID, Period: "2026-08", LimitFen: 10000})
	require.NoError(t, err)
	_, err = repo.CreateTransaction(ctx, accountID, bookID, "refund-expense", "refund-expense-body", TransactionInput{Merchant: "原消费", Kind: "expense", AmountFen: 5000, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: now})
	require.NoError(t, err)
	refund, err := repo.CreateTransaction(ctx, accountID, bookID, "refund-return", "refund-return-body", TransactionInput{Merchant: "商户退款", Kind: "refund", AmountFen: 2000, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: now.Add(time.Minute)})
	require.NoError(t, err)
	require.Equal(t, "refund", refund.Kind)

	accounts, err := repo.ListAccounts(ctx, accountID, bookID)
	require.NoError(t, err)
	balances := make(map[string]int64, len(accounts))
	for _, account := range accounts {
		balances[account.ID] = account.BalanceFen
	}
	require.Equal(t, int64(97000), balances[cash.ID])

	budgets, err := repo.ListBudgets(ctx, accountID, bookID)
	require.NoError(t, err)
	require.Len(t, budgets, 1)
	require.Equal(t, int64(3000), budgets[0].SpentFen)

	report, err := repo.Report(ctx, accountID, bookID, now.Add(-time.Hour), now.Add(time.Hour))
	require.NoError(t, err)
	require.Equal(t, int64(3000), report.SpentFen)
	require.Zero(t, report.IncomeFen)
	require.Len(t, report.Categories, 1)
	require.Equal(t, int64(3000), report.Categories[0].AmountFen)
}

func ptrUint(value uint) *uint { return &value }

func TestUpdateWritesBalancedReversalAndReplacement(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	id, book, cash, _, category := seedLedger(t, repo)
	created, err := repo.CreateTransaction(ctx, id, book, "create", "body", TransactionInput{Merchant: "午餐", Kind: "expense", AmountFen: 2000, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: time.Now().UTC()})
	require.NoError(t, err)
	_, err = repo.UpdateTransaction(ctx, id, book, created.ID, TransactionInput{Merchant: "晚餐", Kind: "expense", AmountFen: 3000, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: time.Now().UTC()}, created.Version)
	require.NoError(t, err)
	type balance struct {
		EntryID       uint
		Debit, Credit int64
	}
	var rows []balance
	db := repo.(*repository).db
	require.NoError(t, db.Raw("SELECT entry_id,SUM(CASE WHEN side='debit' THEN amount_fen ELSE 0 END) debit,SUM(CASE WHEN side='credit' THEN amount_fen ELSE 0 END) credit FROM finance_journal_lines GROUP BY entry_id ORDER BY entry_id").Scan(&rows).Error)
	require.Len(t, rows, 3)
	for _, v := range rows {
		require.Positive(t, v.Debit)
		require.Equal(t, v.Debit, v.Credit)
	}
}

func TestRepaymentMovesBalanceWithoutCreatingExpense(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	id, book, cash, credit, category := seedLedger(t, repo)
	now := time.Now().UTC()
	_, err := repo.CreateTransaction(ctx, id, book, "credit-spend", "credit-body", TransactionInput{Merchant: "采购", Kind: "expense", AmountFen: 5000, SourceAccountID: credit.ID, CategoryID: category.PublicID, OccurredAt: now})
	require.NoError(t, err)
	statement, err := repo.SaveStatement(ctx, id, book, StatementInput{AccountID: credit.ID, Period: now.Format("2006-01"), DueAt: now.AddDate(0, 0, 10), OpeningAmountFen: 1000, TotalFen: 5000})
	require.NoError(t, err)
	updated, err := repo.RecordRepayment(ctx, id, book, statement.PublicID, RepaymentInput{AmountFen: 2000, OccurredAt: now})
	require.NoError(t, err)
	require.Equal(t, int64(2000), updated.PaidFen)
	require.Equal(t, "partial", updated.Status)
	accounts, err := repo.ListAccounts(ctx, id, book)
	require.NoError(t, err)
	byName := map[string]int64{}
	for _, v := range accounts {
		byName[v.Name] = v.BalanceFen
	}
	require.Equal(t, int64(98000), byName[cash.Name])
	require.Equal(t, int64(-3000), byName[credit.Name])
	report, err := repo.Report(ctx, id, book, now.Add(-time.Hour), now.Add(time.Hour))
	require.NoError(t, err)
	require.Equal(t, int64(5000), report.SpentFen)
}

func TestRecognitionRepaymentUsesSelectedSourceAndIsIdempotent(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	accountID, bookID, cash, credit, _ := seedLedger(t, repo)
	now := time.Date(2026, 8, 12, 12, 0, 0, 0, time.UTC)
	statement, err := repo.SaveStatement(ctx, accountID, bookID, StatementInput{AccountID: credit.ID, Period: "2026-08", DueAt: now.AddDate(0, 0, 10), TotalFen: 699061})
	require.NoError(t, err)
	input := RecognitionRepaymentInput{
		StatementPublicID:    statement.PublicID,
		SourceAccountID:      cash.ID,
		DestinationAccountID: credit.ID,
		IdempotencyKey:       "recognition-job:draft",
		BodyHash:             strings.Repeat("b", 64),
		Merchant:             "信用卡还款",
		Note:                 "账单已还清通知",
		AmountFen:            699061,
		OccurredAt:           now,
	}
	require.NoError(t, repo.ValidateRecognitionTransactions(ctx, accountID, bookID, []RecognitionTransactionInput{{TransactionInput: TransactionInput{Merchant: input.Merchant, Note: input.Note, Kind: "repayment", AmountFen: input.AmountFen, SourceAccountID: input.SourceAccountID, DestinationAccountID: input.DestinationAccountID, OccurredAt: input.OccurredAt}, StatementPublicID: input.StatementPublicID, IdempotencyKey: input.IdempotencyKey, BodyHash: input.BodyHash}}, false))
	created, err := repo.RecordRecognitionRepayment(ctx, accountID, bookID, input)
	require.NoError(t, err)
	replayed, err := repo.RecordRecognitionRepayment(ctx, accountID, bookID, input)
	require.NoError(t, err)
	validation := RecognitionTransactionInput{TransactionInput: TransactionInput{Merchant: input.Merchant, Note: input.Note, Kind: "repayment", AmountFen: input.AmountFen, SourceAccountID: input.SourceAccountID, DestinationAccountID: input.DestinationAccountID, OccurredAt: input.OccurredAt}, StatementPublicID: input.StatementPublicID, IdempotencyKey: input.IdempotencyKey, BodyHash: input.BodyHash}
	require.NoError(t, repo.ValidateRecognitionTransactions(ctx, accountID, bookID, []RecognitionTransactionInput{validation}, true))
	validation.BodyHash = strings.Repeat("f", 64)
	require.ErrorContains(t, repo.ValidateRecognitionTransactions(ctx, accountID, bookID, []RecognitionTransactionInput{validation}, true), "不同请求")
	require.Equal(t, created.ID, replayed.ID)
	require.Equal(t, "repayment", created.Kind)
	require.Equal(t, "linked", created.RepaymentLink)
	require.Equal(t, statement.PublicID, replayed.StatementID)
	require.Equal(t, cash.ID, created.SourceAccountID)
	require.Equal(t, credit.ID, created.DestinationAccountID)

	statements, err := repo.ListStatements(ctx, accountID, bookID)
	require.NoError(t, err)
	require.Len(t, statements, 1)
	require.Equal(t, int64(699061), statements[0].PaidFen)
	require.Equal(t, "paid", statements[0].Status)

	db := repo.(*repository).db
	var repaymentCount int64
	require.NoError(t, db.Model(&model.FinanceStatementRepayment{}).Where("statement_id = ?", statement.ID).Count(&repaymentCount).Error)
	require.Equal(t, int64(1), repaymentCount)
	var transactionCount int64
	require.NoError(t, db.Model(&model.FinanceTransaction{}).Where("kind = 'repayment'").Count(&transactionCount).Error)
	require.Equal(t, int64(1), transactionCount)

	accounts, err := repo.ListAccounts(ctx, accountID, bookID)
	require.NoError(t, err)
	balances := make(map[string]int64, len(accounts))
	for _, account := range accounts {
		balances[account.ID] = account.BalanceFen
	}
	require.Equal(t, int64(100000-699061), balances[cash.ID])
	require.Equal(t, int64(699061), balances[credit.ID])
}

func TestRecognitionRepaymentRejectsMismatchedStatementAndOverpayment(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	accountID, bookID, cash, credit, _ := seedLedger(t, repo)
	now := time.Date(2026, 8, 12, 12, 0, 0, 0, time.UTC)
	otherCredit, err := repo.CreateAccount(ctx, accountID, bookID, AccountInput{Name: "另一张信用卡", Type: "credit"})
	require.NoError(t, err)
	statement, err := repo.SaveStatement(ctx, accountID, bookID, StatementInput{AccountID: credit.ID, Period: "2026-08", DueAt: now.AddDate(0, 0, 10), TotalFen: 5000})
	require.NoError(t, err)
	base := RecognitionRepaymentInput{StatementPublicID: statement.PublicID, SourceAccountID: cash.ID, DestinationAccountID: otherCredit.ID, IdempotencyKey: "mismatch", BodyHash: strings.Repeat("c", 64), Merchant: "还款", AmountFen: 1000, OccurredAt: now}
	_, err = repo.RecordRecognitionRepayment(ctx, accountID, bookID, base)
	require.ErrorContains(t, err, "账单与目标信用卡不匹配")

	base.DestinationAccountID = credit.ID
	base.IdempotencyKey = "overpayment"
	base.AmountFen = 5001
	_, err = repo.RecordRecognitionRepayment(ctx, accountID, bookID, base)
	require.ErrorContains(t, err, "超过未还金额")

	base.IdempotencyKey = "same-account"
	base.SourceAccountID = credit.ID
	base.AmountFen = 1000
	_, err = repo.RecordRecognitionRepayment(ctx, accountID, bookID, base)
	require.ErrorContains(t, err, "不能相同")
}

func TestRecognitionBatchValidationAggregatesRepaymentsBeforeWriting(t *testing.T) {
	repo := testRepository(t)
	ctx := context.Background()
	accountID, bookID, cash, credit, _ := seedLedger(t, repo)
	now := time.Date(2026, 8, 12, 12, 0, 0, 0, time.UTC)
	statement, err := repo.SaveStatement(ctx, accountID, bookID, StatementInput{AccountID: credit.ID, Period: "2026-08", DueAt: now.AddDate(0, 0, 10), TotalFen: 5000})
	require.NoError(t, err)
	input := RecognitionTransactionInput{TransactionInput: TransactionInput{Merchant: "信用卡还款", Kind: "repayment", AmountFen: 3000, SourceAccountID: cash.ID, DestinationAccountID: credit.ID, OccurredAt: now}, StatementPublicID: statement.PublicID, IdempotencyKey: "job:draft-a", BodyHash: strings.Repeat("d", 64)}
	second := input
	second.IdempotencyKey = "job:draft-b"
	second.BodyHash = strings.Repeat("e", 64)

	err = repo.ValidateRecognitionTransactions(ctx, accountID, bookID, []RecognitionTransactionInput{input, second}, false)
	require.ErrorContains(t, err, "超过未还金额")

	db := repo.(*repository).db
	var transactionCount int64
	require.NoError(t, db.Model(&model.FinanceTransaction{}).Count(&transactionCount).Error)
	require.Zero(t, transactionCount)
	statements, err := repo.ListStatements(ctx, accountID, bookID)
	require.NoError(t, err)
	require.Zero(t, statements[0].PaidFen)
}

func TestPostgresManualTransactionReliability(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_URL is not configured")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, config.Database{Driver: "postgres", URL: dsn, MaxOpenConnections: 4, MaxIdleConnections: 2, ConnectionLifetime: time.Minute, StatementTimeout: 5 * time.Second})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	require.NoError(t, db.Migrate(ctx, "up"))
	repo := New(db.Gorm)
	user, err := repo.FindOrCreateDevUser(ctx, "postgres-ledger-"+uuid.NewString(), "PostgreSQL账务测试")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	book := books[0]
	account, err := repo.CreateAccount(ctx, user.ID, book.PublicID, AccountInput{Name: "PostgreSQL储蓄卡", Type: "debit", OpeningBalanceFen: 100000})
	require.NoError(t, err)
	categories, err := repo.ListCategories(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	require.NotEmpty(t, categories)
	input := TransactionInput{Merchant: "PostgreSQL午餐", Kind: "expense", AmountFen: 2560, SourceAccountID: account.ID, CategoryID: categories[0].PublicID, OccurredAt: time.Now().UTC()}

	idempotencyKey := "pg-idempotency-" + uuid.NewString()
	bodyHash := strings.Repeat("a", 64)
	created, err := repo.CreateTransaction(ctx, user.ID, book.PublicID, idempotencyKey, bodyHash, input)
	require.NoError(t, err)
	replayed, err := repo.CreateTransaction(ctx, user.ID, book.PublicID, idempotencyKey, bodyHash, input)
	require.NoError(t, err)
	require.Equal(t, created.ID, replayed.ID)

	var snapshot string
	require.NoError(t, db.Gorm.Raw("SELECT snapshot_json::text FROM finance_transaction_versions WHERE transaction_id=(SELECT id FROM finance_transactions WHERE public_id=?) AND version=1", created.ID).Scan(&snapshot).Error)
	var snapshotValue map[string]any
	require.NoError(t, json.Unmarshal([]byte(snapshot), &snapshotValue))
	require.Equal(t, created.ID, snapshotValue["PublicID"])
	var responseJSON string
	require.NoError(t, db.Gorm.Raw("SELECT response_json::text FROM finance_idempotency_records WHERE account_id=? AND key=?", user.ID, idempotencyKey).Scan(&responseJSON).Error)
	var response TransactionDTO
	require.NoError(t, json.Unmarshal([]byte(responseJSON), &response))
	require.Equal(t, created.ID, response.ID)
	var record model.FinanceIdempotencyRecord
	require.NoError(t, db.Gorm.Where("account_id=? AND key=?", user.ID, idempotencyKey).First(&record).Error)
	require.Equal(t, "completed", record.Status)

	accounts, err := repo.ListAccounts(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	require.Equal(t, int64(97440), accounts[0].BalanceFen)

	var transaction model.FinanceTransaction
	require.NoError(t, db.Gorm.Where("public_id=?", created.ID).First(&transaction).Error)
	transactionEntry := model.FinanceJournalEntry{PublicID: newPublicID(), BookID: book.ID, TransactionID: transaction.ID, Status: "draft", EntryType: "original", CreatedAt: time.Now().UTC()}
	sourceAccountID := transaction.SourceAccountID
	err = db.Gorm.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&transactionEntry).Error; err != nil {
			return err
		}
		line := model.FinanceJournalLine{EntryID: transactionEntry.ID, AccountID: &sourceAccountID, Side: "debit", AmountFen: 1, CreatedAt: time.Now().UTC()}
		if err := tx.Create(&line).Error; err != nil {
			return err
		}
		return tx.Model(&transactionEntry).Update("status", "posted").Error
	})
	require.ErrorContains(t, err, "unbalanced finance journal entry")
	credit, err := repo.CreateAccount(ctx, user.ID, book.PublicID, AccountInput{Name: "信用卡", Type: "credit"})
	require.NoError(t, err)
	checkLinkedRepayment(t, repo, user.ID, book.PublicID, *credit)
}

func TestShanghaiBudgetMonthBoundary(t *testing.T) {
	repo := testRepository(t)
	ctx := t.Context()
	id, book, cash, _, cat := seedLedger(t, repo)
	_, err := repo.SaveBudget(ctx, id, book, BudgetInput{CategoryID: cat.PublicID, Period: "2027-01", LimitFen: 5000})
	require.NoError(t, err)
	start := time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)
	for i, at := range []time.Time{start.Add(-time.Second), start, start.Add(time.Hour), start.AddDate(0, 1, 0)} {
		key := uuid.NewString()
		kind := "expense"
		if i == 2 {
			kind = "refund"
		}
		_, err := repo.CreateTransaction(ctx, id, book, key, key, TransactionInput{Merchant: "采购", Kind: kind, AmountFen: int64(500 - 100*i), SourceAccountID: cash.ID, CategoryID: cat.PublicID, OccurredAt: at})
		require.NoError(t, err)
	}
	budgets, err := repo.ListBudgets(ctx, id, book)
	require.NoError(t, err)
	require.Len(t, budgets, 1)
	require.Equal(t, int64(100), budgets[0].SpentFen)
}
