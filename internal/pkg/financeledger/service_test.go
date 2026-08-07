package financeledger

import (
	"context"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/stretchr/testify/require"
)

type ledgerRepositorySpy struct {
	financecore.Repository
	input financecore.TransactionInput
}

func (s *ledgerRepositorySpy) CreateTransaction(_ context.Context, _ uint, _ string, _, _ string, input financecore.TransactionInput) (*financecore.TransactionDTO, error) {
	s.input = input
	return &financecore.TransactionDTO{
		ID:         "transaction-1",
		Merchant:   input.Merchant,
		Kind:       input.Kind,
		Status:     "posted",
		AmountFen:  input.AmountFen,
		OccurredAt: input.OccurredAt,
		CreatedAt:  input.OccurredAt,
		Version:    1,
	}, nil
}

type categoryMatcherSpy struct {
	calls      int
	categoryID string
}

func (s *categoryMatcherSpy) MatchCategory(context.Context, uint, string, string) (string, error) {
	s.calls++
	return s.categoryID, nil
}

func TestCreateTransactionAppliesCategoryRuleOnlyWhenCategoryIsEmpty(t *testing.T) {
	occurredAt := time.Date(2026, 8, 5, 9, 30, 0, 0, time.UTC).Format(time.RFC3339)

	t.Run("matched", func(t *testing.T) {
		repository := &ledgerRepositorySpy{}
		matcher := &categoryMatcherSpy{categoryID: "matched-category"}
		service := NewService(repository, matcher)

		_, err := service.CreateTransaction(context.Background(), 7, "book-1", "key-1", "hash-1", TransactionRequest{
			Merchant: "咖啡店", Kind: "expense", AmountFen: 2500, SourceAccountID: "account-1", OccurredAt: occurredAt,
		})
		require.NoError(t, err)
		require.Equal(t, 1, matcher.calls)
		require.Equal(t, "matched-category", repository.input.CategoryID)
	})

	t.Run("explicit category wins", func(t *testing.T) {
		repository := &ledgerRepositorySpy{}
		matcher := &categoryMatcherSpy{categoryID: "matched-category"}
		service := NewService(repository, matcher)

		_, err := service.CreateTransaction(context.Background(), 7, "book-1", "key-2", "hash-2", TransactionRequest{
			Merchant: "咖啡店", Kind: "expense", AmountFen: 2500, SourceAccountID: "account-1", CategoryID: "chosen-category", OccurredAt: occurredAt,
		})
		require.NoError(t, err)
		require.Zero(t, matcher.calls)
		require.Equal(t, "chosen-category", repository.input.CategoryID)
	})
}
