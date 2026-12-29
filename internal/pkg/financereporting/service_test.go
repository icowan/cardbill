package financereporting

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/stretchr/testify/require"
)

func TestSafeToSpendDoesNotDeductMatchedRepaymentTwice(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "report.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	require.NoError(t, db.Migrate(ctx, "up"))
	repo := financecore.New(db.Gorm)
	user, err := repo.FindOrCreateDevUser(ctx, "report-user", "报表用户")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	book := books[0]
	_, err = repo.CreateAccount(ctx, user.ID, book.PublicID, financecore.AccountInput{Name: "储蓄卡", Type: "debit", OpeningBalanceFen: 100000})
	require.NoError(t, err)
	credit, err := repo.CreateAccount(ctx, user.ID, book.PublicID, financecore.AccountInput{Name: "信用卡", Type: "credit"})
	require.NoError(t, err)
	categories, err := repo.ListCategories(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, location())
	_, err = repo.SaveBaseline(ctx, user.ID, book.PublicID, 100000, 20000, 10000)
	require.NoError(t, err)
	_, err = repo.CreateTransaction(ctx, user.ID, book.PublicID, "card-spend", "body", financecore.TransactionInput{Merchant: "超市", Kind: "expense", AmountFen: 5000, SourceAccountID: credit.ID, CategoryID: categories[0].PublicID, OccurredAt: now})
	require.NoError(t, err)
	statement, err := repo.SaveStatement(ctx, user.ID, book.PublicID, financecore.StatementInput{AccountID: credit.ID, Period: "2026-07", DueAt: now.AddDate(0, 0, 5), OpeningAmountFen: 10000, TotalFen: 15000})
	require.NoError(t, err)
	_, err = repo.RecordRepayment(ctx, user.ID, book.PublicID, statement.PublicID, financecore.RepaymentInput{AmountFen: 3000, OccurredAt: now})
	require.NoError(t, err)
	svc := &service{repository: repo, now: func() time.Time { return now }}
	safe, err := svc.SafeToSpend(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	require.Equal(t, int64(58000), safe.AmountFen)
	require.Equal(t, int64(7000), safe.CardRepaymentsFen)
	require.Equal(t, int64(5000), safe.MonthlySpentFen)
	weekly, err := svc.Weekly(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	require.Len(t, weekly.Daily, 7)
	require.Equal(t, DailyAmount{Date: "2026-07-13", AmountFen: 5000}, weekly.Daily[0])
	require.Equal(t, DailyAmount{Date: "2026-07-19"}, weekly.Daily[6])
	monthly, err := svc.Monthly(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	require.Len(t, monthly.Periods, 6)
	require.Equal(t, Period{Period: "2026-07", SpentFen: 5000, BalanceFen: -5000, TransactionCount: 2}, monthly.Periods[5])
	yearly, err := svc.Yearly(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	require.Len(t, yearly.Periods, 12)
	require.Equal(t, monthly.Periods[5], yearly.Periods[6])
	categoriesReport, err := svc.Categories(ctx, user.ID, book.PublicID)
	require.NoError(t, err)
	require.Equal(t, int64(5000), categoriesReport.TotalFen)
}

func TestTransactionProjectionPreservesKind(t *testing.T) {
	projected := trans(financecore.TransactionDTO{ID: "refund-1", Kind: "refund"})
	require.Equal(t, "refund", projected.Kind)
}

func TestPrimaryGoalDrivesHomeTaskAndWeeklyAction(t *testing.T) {
	cases := []struct {
		goal   string
		title  string
		route  string
		action string
	}{
		{goal: "control_spending", title: "给本月支出设一条预算", route: "/flows/pages/report/index?view=budget", action: "下周把最想控制的支出分类设一个上限"},
		{goal: "track_card_debt", title: "看看信用卡欠款", route: "/flows/pages/account/index?view=statement", action: "下周先核对信用卡账单和未还金额"},
		{goal: "plan_repayment", title: "安排最近一笔还款", route: "/flows/pages/account/index?view=statement", action: "下周优先安排最近到期的一笔还款"},
		{goal: "increase_savings", title: "补充储蓄目标", route: "/flows/pages/report/index?view=goal", action: "下周把储蓄目标拆成一笔可执行金额"},
	}
	for _, tc := range cases {
		t.Run(tc.goal, func(t *testing.T) {
			ctx := context.Background()
			db, err := database.Open(ctx, config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "report.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
			require.NoError(t, db.Migrate(ctx, "up"))
			repo := financecore.New(db.Gorm)
			user, err := repo.FindOrCreateDevUser(ctx, "report-goal-"+tc.goal, "报表用户")
			require.NoError(t, err)
			books, err := repo.ListBooks(ctx, user.ID)
			require.NoError(t, err)
			now := time.Now().UTC()
			require.NoError(t, db.Gorm.Create(&model.FinanceUserProfile{AccountID: user.ID, PrivacyPolicyVersion: "test", PrimaryGoal: tc.goal, OnboardingPath: "organizer", CreatedAt: now, UpdatedAt: now}).Error)

			svc := &service{repository: repo, now: func() time.Time { return now }}
			home, err := svc.Home(ctx, user.ID, books[0].PublicID)
			require.NoError(t, err)
			var goalTask Task
			for _, task := range home.Tasks {
				if task.ID == "goal-"+tc.goal {
					goalTask = task
				}
			}
			require.Equal(t, tc.title, goalTask.Title)
			require.Equal(t, tc.route, goalTask.Route)

			weekly, err := svc.Weekly(ctx, user.ID, books[0].PublicID)
			require.NoError(t, err)
			require.Equal(t, tc.action, weekly.Action)
		})
	}
}
