package financeimport

import (
	"context"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/stretchr/testify/require"
)

func TestConfirmPassesOptionalCategoryToLedgerAndPreservesExplicitCategory(t *testing.T) {
	tests := []struct {
		name             string
		category         string
		expectedCategory string
	}{
		{name: "merchant rule may classify empty category"},
		{name: "explicit category wins", category: "category-explicit", expectedCategory: "category-explicit"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			job := &types.FinanceIngestionJob{PublicID: "job-1", AccountID: 7, BookID: 9, Kind: types.FinanceIngestionJobKindImport, Status: types.FinanceIngestionJobStatusNeedsReview}
			draft := types.FinanceIngestionDraft{PublicID: "draft-1", Selected: true, Merchant: "咖啡店", AmountFen: 2500, AccountPublicID: "account-1", CategoryPublicID: test.category, Version: 1}
			occurred := time.Date(2026, 8, 5, 9, 30, 0, 0, time.UTC)
			draft.OccurredAt = &occurred
			repository := &confirmRepository{job: job, drafts: []types.FinanceIngestionDraft{draft}}
			ledger := &confirmLedger{}
			state := NewMemoryStateStore()
			require.NoError(t, state.Save(context.Background(), 7, "book-1", "job-1", JobState{
				Book:           testBook(),
				Drafts:         map[string]DraftMetadata{"draft-1": {Row: 2, Kind: KindExpense}},
				ImportedDrafts: map[string]string{},
			}))
			service := NewService(repository, nil, confirmBookResolver{}, ledger, nil, WithStateStore(state), WithDuplicateChecker(NoopDuplicateChecker{}))

			result, err := service.Confirm(context.Background(), 7, "book-1", "job-1", ConfirmRequest{})
			require.NoError(t, err)
			require.Equal(t, 1, result.Imported)
			require.Len(t, ledger.requests, 1)
			require.Equal(t, test.expectedCategory, ledger.requests[0].CategoryID)
		})
	}
}

func TestNewServiceWithErrorRequiresExplicitDuplicateChecker(t *testing.T) {
	state := NewMemoryStateStore()
	_, err := NewServiceWithError(nil, nil, nil, nil, nil, WithStateStore(state))
	require.ErrorIs(t, err, ErrDuplicateCheckerNotConfigured)
	_, err = NewServiceWithError(nil, nil, nil, nil, nil, WithStateStore(state), WithDuplicateChecker(NoopDuplicateChecker{}))
	require.NoError(t, err)
}

type confirmRepository struct {
	financeingestion.Repository
	job       *types.FinanceIngestionJob
	drafts    []types.FinanceIngestionDraft
	completed bool
}

func (r *confirmRepository) GetJob(context.Context, uint, string, string) (*types.FinanceIngestionJob, error) {
	return r.job, nil
}

func (r *confirmRepository) ListDrafts(context.Context, uint, string, string) ([]types.FinanceIngestionDraft, error) {
	return append([]types.FinanceIngestionDraft(nil), r.drafts...), nil
}

func (r *confirmRepository) CompleteJob(context.Context, uint, string, string, string, time.Time) error {
	r.completed = true
	return nil
}

type confirmBookResolver struct{}

func (confirmBookResolver) Resolve(context.Context, uint, string, bool) (BookSettings, error) {
	return testBook(), nil
}

type confirmLedger struct {
	requests []LedgerWriteRequest
}

func (l *confirmLedger) Write(_ context.Context, _ uint, request LedgerWriteRequest) (LedgerWriteResult, error) {
	l.requests = append(l.requests, request)
	return LedgerWriteResult{TransactionPublicID: "transaction-1"}, nil
}
