package financeplanning

import (
	"context"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/stretchr/testify/require"
)

type planningRepositorySpy struct {
	financecore.Repository
	budgetInput financecore.BudgetInput
	goalInput   financecore.GoalInput
}

func (s *planningRepositorySpy) SaveBudget(_ context.Context, _ uint, _ string, input financecore.BudgetInput) (*financecore.BudgetDTO, error) {
	s.budgetInput = input
	return &financecore.BudgetDTO{ID: "budget-1", CategoryID: input.CategoryID, Category: "加油", LimitFen: input.LimitFen, Period: input.Period}, nil
}

func (s *planningRepositorySpy) SaveGoal(_ context.Context, _ uint, _ string, input financecore.GoalInput) (*model.FinanceSavingsGoal, error) {
	s.goalInput = input
	return &model.FinanceSavingsGoal{PublicID: input.ID, Name: input.Name, TargetFen: input.TargetFen, SavedFen: input.SavedFen, DueAt: input.DueAt}, nil
}

func TestSaveBudgetPassesCategoryPublicID(t *testing.T) {
	repository := &planningRepositorySpy{}
	service := NewService(repository)

	result, err := service.SaveBudget(context.Background(), 7, "book-1", BudgetRequest{CategoryID: "category-fuel", LimitFen: 40000, Period: "2026-08"})

	require.NoError(t, err)
	require.Equal(t, "category-fuel", repository.budgetInput.CategoryID)
	require.Equal(t, "category-fuel", result.CategoryID)
}

func TestSaveBudgetPassesExistingBudgetIdentity(t *testing.T) {
	repository := &planningRepositorySpy{}
	service := NewService(repository)

	_, err := service.SaveBudget(context.Background(), 7, "book-1", BudgetRequest{ID: "budget-1", CategoryID: "category-fuel", LimitFen: 50000, Period: "2026-08"})

	require.NoError(t, err)
	require.Equal(t, "budget-1", repository.budgetInput.ID)
	require.Equal(t, int64(50000), repository.budgetInput.LimitFen)
}

func TestSaveGoalPreservesExplicitZeroSavedAmount(t *testing.T) {
	repository := &planningRepositorySpy{}
	service := NewService(repository)
	dueAt := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	result, err := service.SaveGoal(context.Background(), 7, "book-1", GoalRequest{ID: "goal-1", Name: "旅行", TargetFen: 100000, SavedFen: 0, DueAt: dueAt.Format(time.RFC3339)})

	require.NoError(t, err)
	require.Zero(t, repository.goalInput.SavedFen)
	require.Zero(t, result.SavedFen)
}
