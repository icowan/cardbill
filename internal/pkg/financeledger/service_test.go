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
	input        financecore.TransactionInput
	accountPatch financecore.AccountPatchInput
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

func (s *ledgerRepositorySpy) UpdateAccountDetails(_ context.Context, _ uint, _, _ string, input financecore.AccountPatchInput) (*financecore.AccountBalance, error) {
	s.accountPatch = input
	return &financecore.AccountBalance{ID: "account-1", Name: *input.Name, Type: "debit", Institution: *input.Institution, LastFour: *input.LastFour, RecognitionAliases: *input.RecognitionAliases, BalanceFen: *input.BalanceFen, IncludeInNetWorth: *input.IncludeInNetWorth, TypeEditable: true}, nil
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

func TestPatchAccountPassesOnlyExplicitFields(t *testing.T) {
	repository := &ledgerRepositorySpy{}
	service := NewService(repository)
	name := "工资卡"
	institution := "招商银行"
	lastFour := "1234"
	aliases := []string{"招行", "工资卡"}
	balance := int64(880000)
	include := false

	result, err := service.PatchAccount(context.Background(), 7, "book-1", "account-1", AccountPatchRequest{Name: &name, Institution: &institution, LastFour: &lastFour, RecognitionAliases: &aliases, BalanceFen: &balance, IncludeInNetWorth: &include})

	require.NoError(t, err)
	require.Same(t, &name, repository.accountPatch.Name)
	require.Nil(t, repository.accountPatch.Type)
	require.Equal(t, aliases, result.RecognitionAliases)
	require.False(t, result.IncludeInNetWorth)
	require.True(t, result.TypeEditable)
}
