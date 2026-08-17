package financeplanning

import (
	"context"
	"github.com/go-kit/log"
	"time"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(l log.Logger) func(Service) Service {
	return func(n Service) Service {
		return &loggingService{Service: n, logger: log.With(l, "service", "financeplanning")}
	}
}
func (l *loggingService) GetBaseline(c context.Context, id uint, b string) (v *BaselineResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "GetBaseline", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.GetBaseline(c, id, b)
}

func (l *loggingService) ListBudgets(c context.Context, id uint, b string) (v []BudgetResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListBudgets", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.ListBudgets(c, id, b)
}

func (l *loggingService) SaveBudget(c context.Context, id uint, b string, request BudgetRequest) (v *BudgetResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "SaveBudget", "accountId", id, "bookId", b, "categoryId", request.CategoryID, "period", request.Period, "took", time.Since(start), "err", e)
	}()
	return l.Service.SaveBudget(c, id, b, request)
}

func (l *loggingService) ListGoals(c context.Context, id uint, b string) (v []GoalResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListGoals", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.ListGoals(c, id, b)
}

func (l *loggingService) SaveGoal(c context.Context, id uint, b string, request GoalRequest) (v *GoalResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "SaveGoal", "accountId", id, "bookId", b, "goalPublicId", request.ID, "took", time.Since(start), "err", e)
	}()
	return l.Service.SaveGoal(c, id, b, request)
}
