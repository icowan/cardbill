package financetimeline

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
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func testTimelineRepositories(t *testing.T) (Repository, financecore.Repository, *gorm.DB, uint, string, financecore.AccountBalance, financecore.AccountBalance, model.FinanceCategory) {
	t.Helper()
	db, err := database.Open(context.Background(), config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "finance.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(context.Background(), "up"))
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	core := financecore.New(db.Gorm)
	user, err := core.FindOrCreateDevUser(context.Background(), "timeline-user", "时间线用户")
	require.NoError(t, err)
	books, err := core.ListBooks(context.Background(), user.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	cash, err := core.CreateAccount(context.Background(), user.ID, books[0].PublicID, financecore.AccountInput{Name: "现金账户", Type: "cash"})
	require.NoError(t, err)
	credit, err := core.CreateAccount(context.Background(), user.ID, books[0].PublicID, financecore.AccountInput{Name: "信用卡", Type: "credit"})
	require.NoError(t, err)
	categories, err := core.ListCategories(context.Background(), user.ID, books[0].PublicID)
	require.NoError(t, err)
	return New(db.Gorm), core, db.Gorm, user.ID, books[0].PublicID, *cash, *credit, categories[0]
}

func TestListCalendarUsesBookTimezoneAndExistingFacts(t *testing.T) {
	timelineRepository, core, db, accountID, bookID, cash, credit, category := testTimelineRepositories(t)
	ctx := context.Background()
	incomeCategory, err := core.CreateCategory(ctx, accountID, bookID, financecore.CategoryInput{Name: "工资", Kind: "income"})
	require.NoError(t, err)

	_, err = core.CreateTransaction(ctx, accountID, bookID, "calendar-boundary", "calendar-boundary-body", financecore.TransactionInput{Merchant: "月初交易", Kind: "expense", AmountFen: 100, SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: time.Date(2026, 7, 31, 16, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	_, err = core.CreateTransaction(ctx, accountID, bookID, "calendar-month-end", "calendar-month-end-body", financecore.TransactionInput{Merchant: "月末交易", Kind: "income", AmountFen: 200, SourceAccountID: cash.ID, CategoryID: incomeCategory.PublicID, OccurredAt: time.Date(2026, 8, 31, 15, 59, 59, 0, time.UTC)})
	require.NoError(t, err)
	_, err = core.CreateTransaction(ctx, accountID, bookID, "calendar-next-month", "calendar-next-month-body", financecore.TransactionInput{Merchant: "下月交易", Kind: "income", AmountFen: 300, SourceAccountID: cash.ID, CategoryID: incomeCategory.PublicID, OccurredAt: time.Date(2026, 8, 31, 16, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	statement, err := core.SaveStatement(ctx, accountID, bookID, financecore.StatementInput{AccountID: credit.ID, Period: "2026-08", DueAt: time.Date(2026, 8, 4, 16, 0, 0, 0, time.UTC), TotalFen: 1000})
	require.NoError(t, err)
	_, err = core.CreateLiability(ctx, accountID, bookID, financecore.LiabilityInput{Name: "房贷", BalanceFen: 800000, MonthlyPaymentFen: 50000, NextDueAt: time.Date(2026, 8, 9, 16, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	repaymentID, err := uuid.NewV7()
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.FinanceStatementRepayment{PublicID: repaymentID.String(), BookID: statement.BookID, StatementID: statement.ID, AmountFen: 200, OccurredAt: time.Date(2026, 8, 6, 16, 0, 0, 0, time.UTC), CreatedBy: accountID, CreatedAt: time.Now().UTC()}).Error)

	result, err := timelineRepository.ListCalendar(ctx, accountID, bookID, "2026-08")
	require.NoError(t, err)
	require.Equal(t, "Asia/Shanghai", result.Timezone)
	require.Len(t, result.Events, 5)
	require.Equal(t, "2026-08-01", result.Events[0].At.In(timeLocation(t)).Format("2006-01-02"))
	for _, event := range result.Events {
		require.NotEqual(t, "下月交易", event.Title)
	}
	require.Equal(t, []string{EventTransaction, EventCreditCardStatement, EventCreditCardRepayment, EventLiability, EventTransaction}, eventTypes(result.Events))
}

func TestListTimelineFiltersSortsAndScopes(t *testing.T) {
	timelineRepository, core, _, accountID, bookID, cash, _, category := testTimelineRepositories(t)
	ctx := context.Background()
	for i, at := range []time.Time{
		time.Date(2026, 8, 2, 2, 0, 0, 0, time.UTC),
		time.Date(2026, 8, 1, 16, 0, 0, 0, time.UTC),
	} {
		_, err := core.CreateTransaction(ctx, accountID, bookID, "timeline-"+string(rune('a'+i)), "timeline-body-"+string(rune('a'+i)), financecore.TransactionInput{Merchant: "交易", Kind: "expense", AmountFen: int64(100 + i), SourceAccountID: cash.ID, CategoryID: category.PublicID, OccurredAt: at})
		require.NoError(t, err)
	}
	result, err := timelineRepository.ListTimeline(ctx, accountID, bookID, "2026-08-01", "2026-08-03", []string{EventTransaction})
	require.NoError(t, err)
	require.Len(t, result.Events, 2)
	require.True(t, result.Events[0].At.Before(result.Events[1].At))
	result, err = timelineRepository.ListTimeline(ctx, accountID, bookID, "2026-08-01", "2026-08-03", []string{"scheduled"})
	require.NoError(t, err)
	require.Empty(t, result.Events)
	_, err = timelineRepository.ListTimeline(ctx, accountID, bookID, "2026-08-03", "2026-08-01", nil)
	require.ErrorContains(t, err, "from 必须早于 to")
	otherUser, err := core.FindOrCreateDevUser(ctx, "timeline-other", "其他用户")
	require.NoError(t, err)
	_, err = timelineRepository.ListTimeline(ctx, otherUser.ID, bookID, "2026-08-01", "2026-08-03", nil)
	require.ErrorContains(t, err, "无权")
	otherBook, err := core.CreateBook(ctx, accountID, "空时间线")
	require.NoError(t, err)
	empty, err := timelineRepository.ListCalendar(ctx, accountID, otherBook.PublicID, "2026-08")
	require.NoError(t, err)
	require.NotNil(t, empty.Events)
	require.Empty(t, empty.Events)
}

func TestTimelineIncludesOnlyPendingRecurringOccurrences(t *testing.T) {
	timelineRepository, core, db, accountID, bookPublicID, cash, _, category := testTimelineRepositories(t)
	ctx := context.Background()
	var book model.FinanceBook
	require.NoError(t, db.Where("public_id = ?", bookPublicID).First(&book).Error)
	now := time.Now().UTC()
	ruleID, err := uuid.NewV7()
	require.NoError(t, err)
	rule := types.FinanceRecurringRule{
		PublicID:      ruleID.String(),
		BookID:        book.ID,
		Kind:          "expense",
		Frequency:     "monthly",
		IntervalCount: 1,
		LocalTime:     "09:00:00",
		Monthday:      intPointer(10),
		Timezone:      "Asia/Shanghai",
		Merchant:      "房租",
		AmountFen:     500000,
		AccountID:     cash.InternalID,
		CategoryID:    category.ID,
		StartDate:     time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
		Enabled:       true,
		CreatedBy:     accountID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	require.NoError(t, db.Create(&rule).Error)
	pendingAt := time.Date(2026, 8, 10, 1, 0, 0, 0, time.UTC)
	confirmedAt := time.Date(2026, 8, 11, 1, 0, 0, 0, time.UTC)
	transaction, err := core.CreateTransaction(ctx, accountID, bookPublicID, "recurring-confirmed", "recurring-confirmed-body", financecore.TransactionInput{
		Merchant:        rule.Merchant,
		Kind:            rule.Kind,
		AmountFen:       rule.AmountFen,
		SourceAccountID: cash.ID,
		CategoryID:      category.PublicID,
		OccurredAt:      confirmedAt,
	})
	require.NoError(t, err)
	for _, occurrence := range []types.FinanceRecurringOccurrence{
		newTimelineOccurrence(t, book.ID, rule.ID, "pending", pendingAt, nil, now),
		newTimelineOccurrence(t, book.ID, rule.ID, "confirmed", confirmedAt, &transaction.ID, now),
		newTimelineOccurrence(t, book.ID, rule.ID, "skipped", time.Date(2026, 8, 12, 1, 0, 0, 0, time.UTC), nil, now),
	} {
		require.NoError(t, db.Create(&occurrence).Error)
	}

	calendar, err := timelineRepository.ListCalendar(ctx, accountID, bookPublicID, "2026-08")
	require.NoError(t, err)
	var recurringEvents, confirmedTransactions int
	for _, event := range calendar.Events {
		switch event.Type {
		case EventRecurringOccurrence:
			recurringEvents++
			require.Equal(t, "pending", event.Status)
			require.True(t, event.Scheduled)
			require.False(t, event.Actual)
		case EventTransaction:
			if event.SourceID == transaction.ID {
				confirmedTransactions++
			}
		}
	}
	require.Equal(t, 1, recurringEvents)
	require.Equal(t, 1, confirmedTransactions)

	timeline, err := timelineRepository.ListTimeline(ctx, accountID, bookPublicID, "2026-08-01", "2026-08-31", []string{EventRecurringOccurrence})
	require.NoError(t, err)
	require.Len(t, timeline.Events, 1)
	require.Equal(t, pendingAt, timeline.Events[0].At)
}

func newTimelineOccurrence(t *testing.T, bookID, ruleID uint, status string, scheduledAt time.Time, transactionID *string, now time.Time) types.FinanceRecurringOccurrence {
	t.Helper()
	publicID, err := uuid.NewV7()
	require.NoError(t, err)
	return types.FinanceRecurringOccurrence{
		PublicID:            publicID.String(),
		BookID:              bookID,
		RuleID:              ruleID,
		ScheduledAt:         scheduledAt,
		IdempotencyKey:      "timeline:" + publicID.String(),
		Status:              status,
		Version:             1,
		TransactionPublicID: transactionID,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
}

func intPointer(value int) *int { return &value }

func eventTypes(events []Event) []string {
	result := make([]string, len(events))
	for i := range events {
		result[i] = events[i].Type
	}
	return result
}

func timeLocation(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	return location
}

func TestLinkedRepaymentAppearsOnceAndTracksDeletion(t *testing.T) {
	timeline, core, _, id, book, cash, credit, _ := testTimelineRepositories(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	st, err := core.SaveStatement(ctx, id, book, financecore.StatementInput{AccountID: credit.ID, Period: "2026-12", TotalFen: 1000, DueAt: now.AddDate(0, 1, 0)})
	require.NoError(t, err)
	paid, err := core.RecordRepayment(ctx, id, book, st.PublicID, financecore.RepaymentInput{SourceAccountID: cash.ID, Version: st.Version, AmountFen: 200, IdempotencyKey: "pay", OccurredAt: now})
	require.NoError(t, err)
	check := func(count int) {
		calendar, err := timeline.ListCalendar(ctx, id, book, "2026-12")
		require.NoError(t, err)
		require.Len(t, calendar.Events, count)
		payments, err := timeline.ListTimeline(ctx, id, book, "2026-12-01", "2026-12-31", []string{"repayment"})
		require.NoError(t, err)
		require.Len(t, payments.Events, count)
	}
	check(1)
	require.NoError(t, core.DeleteTransaction(ctx, id, book, paid.TransactionID, 1))
	check(0)
	_, err = core.RestoreTransaction(ctx, id, book, paid.TransactionID, 2)
	require.NoError(t, err)
	check(1)
}
