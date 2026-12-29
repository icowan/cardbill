package financeplanning

import (
	"context"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"time"
)

type Service interface {
	GetBaseline(context.Context, uint, string) (*BaselineResponse, error)
	SaveBaseline(context.Context, uint, string, BaselineRequest) (*BaselineResponse, error)
	ListBudgets(context.Context, uint, string) ([]BudgetResponse, error)
	SaveBudget(context.Context, uint, string, BudgetRequest) (*BudgetResponse, error)
	ListGoals(context.Context, uint, string) ([]GoalResponse, error)
	SaveGoal(context.Context, uint, string, GoalRequest) (*GoalResponse, error)
}
type service struct{ repository financecore.Repository }

func NewService(r financecore.Repository) Service { return &service{repository: r} }
func (s *service) GetBaseline(ctx context.Context, id uint, book string) (*BaselineResponse, error) {
	v, err := s.repository.GetBaseline(ctx, id, book)
	if err != nil {
		return nil, err
	}
	return &BaselineResponse{MonthlyIncomeFen: v.MonthlyIncomeFen, MonthlyFixedCostsFen: v.MonthlyFixedCostsFen, MonthlyGoalFen: v.MonthlyGoalFen}, nil
}
func (s *service) SaveBaseline(ctx context.Context, id uint, book string, r BaselineRequest) (*BaselineResponse, error) {
	v, err := s.repository.SaveBaseline(ctx, id, book, r.MonthlyIncomeFen, r.MonthlyFixedCostsFen, r.MonthlyGoalFen)
	if err != nil {
		return nil, err
	}
	return &BaselineResponse{MonthlyIncomeFen: v.MonthlyIncomeFen, MonthlyFixedCostsFen: v.MonthlyFixedCostsFen, MonthlyGoalFen: v.MonthlyGoalFen}, nil
}
func (s *service) ListBudgets(ctx context.Context, id uint, book string) ([]BudgetResponse, error) {
	rows, err := s.repository.ListBudgets(ctx, id, book)
	if err != nil {
		return nil, err
	}
	out := make([]BudgetResponse, len(rows))
	for i, v := range rows {
		out[i] = BudgetResponse{ID: v.ID, CategoryID: v.CategoryID, Category: v.Category, LimitFen: v.LimitFen, SpentFen: v.SpentFen, Period: v.Period}
	}
	return out, nil
}
func (s *service) SaveBudget(ctx context.Context, id uint, book string, r BudgetRequest) (*BudgetResponse, error) {
	v, err := s.repository.SaveBudget(ctx, id, book, financecore.BudgetInput{ID: r.ID, CategoryID: r.CategoryID, Category: r.Category, LimitFen: r.LimitFen, Period: r.Period})
	if err != nil {
		return nil, err
	}
	return &BudgetResponse{ID: v.ID, CategoryID: v.CategoryID, Category: v.Category, LimitFen: v.LimitFen, SpentFen: v.SpentFen, Period: v.Period}, nil
}
func (s *service) ListGoals(ctx context.Context, id uint, book string) ([]GoalResponse, error) {
	rows, err := s.repository.ListGoals(ctx, id, book)
	if err != nil {
		return nil, err
	}
	out := make([]GoalResponse, len(rows))
	for i, v := range rows {
		out[i] = GoalResponse{ID: v.PublicID, Name: v.Name, TargetFen: v.TargetFen, SavedFen: v.SavedFen, DueAt: v.DueAt.UTC().Format(time.RFC3339)}
	}
	return out, nil
}
func (s *service) SaveGoal(ctx context.Context, id uint, book string, r GoalRequest) (*GoalResponse, error) {
	due, err := time.Parse(time.RFC3339, r.DueAt)
	if err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "dueAt 必须是 ISO 8601")
	}
	v, err := s.repository.SaveGoal(ctx, id, book, financecore.GoalInput{ID: r.ID, Name: r.Name, TargetFen: r.TargetFen, SavedFen: r.SavedFen, DueAt: due})
	if err != nil {
		return nil, err
	}
	return &GoalResponse{ID: v.PublicID, Name: v.Name, TargetFen: v.TargetFen, SavedFen: v.SavedFen, DueAt: v.DueAt.UTC().Format(time.RFC3339)}, nil
}
