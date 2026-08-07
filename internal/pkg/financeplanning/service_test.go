package financeplanning

import (
	"context"
	"testing"

	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/stretchr/testify/require"
)

type planningRepositorySpy struct {
	financecore.Repository
	budgetInput financecore.BudgetInput
}

func (s *planningRepositorySpy) SaveBudget(_ context.Context, _ uint, _ string, input financecore.BudgetInput) (*financecore.BudgetDTO, error) {
	s.budgetInput = input
	return &financecore.BudgetDTO{ID: "budget-1", CategoryID: input.CategoryID, Category: "加油", LimitFen: input.LimitFen, Period: input.Period}, nil
}

func TestSaveBudgetPassesCategoryPublicID(t *testing.T) {
	repository := &planningRepositorySpy{}
	service := NewService(repository)

	result, err := service.SaveBudget(context.Background(), 7, "book-1", BudgetRequest{CategoryID: "category-fuel", LimitFen: 40000, Period: "2026-08"})

	require.NoError(t, err)
	require.Equal(t, "category-fuel", repository.budgetInput.CategoryID)
	require.Equal(t, "category-fuel", result.CategoryID)
}
