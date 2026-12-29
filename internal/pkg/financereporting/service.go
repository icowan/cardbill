package financereporting

import (
	"context"
	"fmt"
	"time"

	"github.com/icowan/cardbill/internal/repository/financecore"
)

type Service interface {
	Home(context.Context, uint, string) (*HomeSnapshot, error)
	SafeToSpend(context.Context, uint, string) (*SafeToSpend, error)
	Weekly(context.Context, uint, string) (*WeeklyReport, error)
	Monthly(context.Context, uint, string) (*AnalyticsSnapshot, error)
	Yearly(context.Context, uint, string) (*AnalyticsSnapshot, error)
	Categories(context.Context, uint, string) (*AnalyticsSnapshot, error)
	UpdateAction(context.Context, uint, string, string) (*WeeklyReport, error)
	DismissTask(context.Context, uint, string, string) error
}
type service struct {
	repository financecore.Repository
	now        func() time.Time
}

func NewService(r financecore.Repository) Service { return &service{repository: r, now: time.Now} }
func location() *time.Location {
	v, e := time.LoadLocation("Asia/Shanghai")
	if e != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return v
}
func monthBounds(now time.Time) (time.Time, time.Time) {
	v := now.In(location())
	start := time.Date(v.Year(), v.Month(), 1, 0, 0, 0, 0, v.Location())
	return start, start.AddDate(0, 1, 0)
}
func weekBounds(now time.Time) (time.Time, time.Time) {
	v := now.In(location())
	days := (int(v.Weekday()) + 6) % 7
	start := time.Date(v.Year(), v.Month(), v.Day()-days, 0, 0, 0, 0, v.Location())
	return start, start.AddDate(0, 0, 7)
}
func (s *service) SafeToSpend(c context.Context, id uint, b string) (*SafeToSpend, error) {
	baseline, e := s.repository.GetBaseline(c, id, b)
	if e != nil {
		return nil, e
	}
	start, end := monthBounds(s.now())
	report, e := s.repository.Report(c, id, b, start, end)
	if e != nil {
		return nil, e
	}
	statements, e := s.repository.ListStatements(c, id, b)
	if e != nil {
		return nil, e
	}
	var openingDue int64
	for _, v := range statements {
		if v.Status == "paid" || v.DueAt.Before(start) || !v.DueAt.Before(end) {
			continue
		}
		paidAgainstOpening := v.PaidFen
		if paidAgainstOpening > v.OpeningAmountFen {
			paidAgainstOpening = v.OpeningAmountFen
		}
		openingDue += v.OpeningAmountFen - paidAgainstOpening
	}
	remaining := int(end.Sub(s.now().In(location())).Hours()/24) + 1
	if remaining < 0 {
		remaining = 0
	}
	status := "ready"
	explanation := "收入减去固定支出、储蓄目标、本月消费和期初欠款"
	if baseline.MonthlyIncomeFen == 0 {
		status = "insufficient_data"
		explanation = "补充每月收入后才能计算可安排金额"
	}
	amount := baseline.MonthlyIncomeFen - baseline.MonthlyFixedCostsFen - baseline.MonthlyGoalFen - report.SpentFen - openingDue
	return &SafeToSpend{MonthlySpentFen: report.SpentFen, AmountFen: amount, Status: status, IncomeFen: baseline.MonthlyIncomeFen, FixedCostsFen: baseline.MonthlyFixedCostsFen, CardRepaymentsFen: openingDue, GoalContributionFen: baseline.MonthlyGoalFen, DaysRemaining: remaining, Explanation: explanation}, nil
}
func trans(v financecore.TransactionDTO) Transaction {
	return Transaction{RepaymentLink: v.RepaymentLink, StatementID: v.StatementID, ID: v.ID, Kind: v.Kind, Merchant: v.Merchant, Category: v.Category, AmountFen: v.AmountFen, AccountName: v.AccountName, OccurredAt: v.OccurredAt.UTC().Format(time.RFC3339), Status: v.Status, Note: v.Note}
}

func taskForGoal(primaryGoal string) (Task, bool) {
	base := Task{ID: "goal-" + primaryGoal, Tone: "normal"}
	switch primaryGoal {
	case "control_spending":
		base.Title = "给本月支出设一条预算"
		base.Detail = "先从最想控制的分类开始"
		base.Route = "/flows/pages/report/index?view=budget"
	case "track_card_debt":
		base.Title = "看看信用卡欠款"
		base.Detail = "确认当前账单和未还金额"
		base.Route = "/flows/pages/account/index?view=statement"
	case "plan_repayment":
		base.Title = "安排最近一笔还款"
		base.Detail = "先处理最接近到期的账单"
		base.Route = "/flows/pages/account/index?view=statement"
	case "increase_savings":
		base.Title = "补充储蓄目标"
		base.Detail = "把每月想存的钱变成一个可追踪目标"
		base.Route = "/flows/pages/report/index?view=goal"
	default:
		return Task{}, false
	}
	return base, true
}

func defaultWeeklyAction(primaryGoal string) string {
	switch primaryGoal {
	case "control_spending":
		return "下周把最想控制的支出分类设一个上限"
	case "track_card_debt":
		return "下周先核对信用卡账单和未还金额"
	case "plan_repayment":
		return "下周优先安排最近到期的一笔还款"
	case "increase_savings":
		return "下周把储蓄目标拆成一笔可执行金额"
	default:
		return "下周继续记录并复盘"
	}
}

func (s *service) Home(c context.Context, id uint, b string) (*HomeSnapshot, error) {
	book, e := s.repository.GetAuthorizedBook(c, id, b)
	if e != nil {
		return nil, e
	}
	safe, e := s.SafeToSpend(c, id, b)
	if e != nil {
		return nil, e
	}
	start, end := weekBounds(s.now())
	report, e := s.repository.Report(c, id, b, start, end)
	if e != nil {
		return nil, e
	}
	tasks := []Task{}
	dismissed, e := s.repository.IsTaskDismissed(c, id, b, "complete-baseline")
	if e != nil {
		return nil, e
	}
	if safe.Status == "insufficient_data" && !dismissed {
		tasks = append(tasks, Task{ID: "complete-baseline", Title: "补充收支基线", Detail: "填写月收入和固定支出", Tone: "normal", Route: "/flows/pages/onboarding/index?mode=baseline"})
	}
	profile, e := s.repository.GetUserProfile(c, id)
	if e != nil {
		return nil, e
	}
	if profile != nil {
		if task, ok := taskForGoal(profile.PrimaryGoal); ok {
			tasks = append(tasks, task)
		}
	}
	recent := make([]Transaction, len(report.Recent))
	for i, v := range report.Recent {
		recent[i] = trans(v)
	}
	return &HomeSnapshot{Book: Book{ID: book.PublicID, Name: book.Name, Kind: book.Kind, Role: book.Role}, SafeToSpend: *safe, Tasks: tasks, RecentTransactions: recent, WeeklySpentFen: report.SpentFen}, nil
}
func (s *service) Weekly(c context.Context, id uint, b string) (*WeeklyReport, error) {
	start, end := weekBounds(s.now())
	current, e := s.repository.Report(c, id, b, start, end)
	if e != nil {
		return nil, e
	}
	previous, e := s.repository.Report(c, id, b, start.AddDate(0, 0, -7), start)
	if e != nil {
		return nil, e
	}
	status := "ready"
	if current.TransactionCount < 2 {
		status = "insufficient_data"
	}
	change := 0
	if previous.SpentFen > 0 {
		change = int((current.SpentFen - previous.SpentFen) * 100 / previous.SpentFen)
	}
	summary := make([]CategorySummary, len(current.Categories))
	top := ""
	for i, v := range current.Categories {
		percent := 0
		if current.SpentFen > 0 {
			percent = int(v.AmountFen * 100 / current.SpentFen)
		}
		summary[i] = CategorySummary{Name: v.Name, AmountFen: v.AmountFen, Percent: percent}
		if i == 0 {
			top = v.Name
		}
	}
	insight := "本周数据还不够，继续记录每一笔"
	if status == "ready" {
		insight = fmt.Sprintf("本周最大支出是%s", top)
	}
	action, e := s.repository.GetReportAction(c, id, b, start.Format("2006-01-02"))
	if e != nil {
		return nil, e
	}
	if action == "" {
		profile, e := s.repository.GetUserProfile(c, id)
		if e != nil {
			return nil, e
		}
		if profile != nil {
			action = defaultWeeklyAction(profile.PrimaryGoal)
		} else {
			action = defaultWeeklyAction("")
		}
	}
	daily := make([]DailyAmount, 7)
	for i := range daily {
		date := start.AddDate(0, 0, i).Format(time.DateOnly)
		daily[i] = DailyAmount{Date: date, AmountFen: current.Daily[date]}
	}
	return &WeeklyReport{IncomeFen: current.IncomeFen, PreviousSpentFen: previous.SpentFen, Daily: daily, WeekLabel: start.Format("01月02日") + " - " + end.AddDate(0, 0, -1).Format("01月02日"), Status: status, SpentFen: current.SpentFen, ChangePercent: change, TopCategory: top, Insight: insight, Action: action, CategorySummary: summary}, nil
}
func (s *service) UpdateAction(c context.Context, id uint, b, action string) (*WeeklyReport, error) {
	start, _ := weekBounds(s.now())
	if e := s.repository.SaveReportAction(c, id, b, start.Format("2006-01-02"), action); e != nil {
		return nil, e
	}
	return s.Weekly(c, id, b)
}
func (s *service) DismissTask(c context.Context, id uint, b, task string) error {
	return s.repository.DismissTask(c, id, b, task)
}
func (s *service) Monthly(c context.Context, id uint, b string) (*AnalyticsSnapshot, error) {
	now := s.now().In(location())
	start := time.Date(now.Year(), now.Month()-5, 1, 0, 0, 0, 0, now.Location())
	return s.periods(c, id, b, start, 6, "月度现金流", "近 6 个月共支出")
}
func (s *service) Yearly(c context.Context, id uint, b string) (*AnalyticsSnapshot, error) {
	now := s.now().In(location())
	start := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	return s.periods(c, id, b, start, 12, fmt.Sprintf("%d 年支出", now.Year()), "全年累计")
}
func (s *service) periods(c context.Context, id uint, b string, start time.Time, count int, title, label string) (*AnalyticsSnapshot, error) {
	result := &AnalyticsSnapshot{Title: title, Points: make([]AnalyticsPoint, count), Periods: make([]Period, count)}
	for i := range result.Periods {
		end := start.AddDate(0, 1, 0)
		v, err := s.repository.Report(c, id, b, start, end)
		if err != nil {
			return nil, err
		}
		result.Points[i] = AnalyticsPoint{Label: start.Format("1月"), AmountFen: v.SpentFen}
		result.Periods[i] = Period{Period: start.Format("2006-01"), IncomeFen: v.IncomeFen, SpentFen: v.SpentFen, BalanceFen: v.IncomeFen - v.SpentFen, TransactionCount: v.TransactionCount}
		result.TotalFen += v.SpentFen
		start = end
	}
	result.Summary = fmt.Sprintf("%s ¥%.2f", label, float64(result.TotalFen)/100)
	return result, nil
}
func (s *service) Categories(c context.Context, id uint, b string) (*AnalyticsSnapshot, error) {
	start, end := monthBounds(s.now())
	v, e := s.repository.Report(c, id, b, start, end)
	if e != nil {
		return nil, e
	}
	points := make([]AnalyticsPoint, len(v.Categories))
	for i, p := range v.Categories {
		points[i] = AnalyticsPoint{Label: p.Name, AmountFen: p.AmountFen}
	}
	return &AnalyticsSnapshot{Title: "分类报表", TotalFen: v.SpentFen, Summary: "本月支出按分类汇总", Points: points}, nil
}
