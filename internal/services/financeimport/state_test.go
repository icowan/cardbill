package financeimport

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/icowan/cardbill/internal/repository/financeimportstate"
	"github.com/stretchr/testify/require"
)

func TestRepositoryStateStoreSupportsMaximumRowsWithinPayloadBound(t *testing.T) {
	repository := &capturingStateRepository{}
	store := NewRepositoryStateStore(repository)
	state := JobState{
		Book:           testBook(),
		Drafts:         make(map[string]DraftMetadata, DefaultLimits().MaxRows),
		ImportedDrafts: make(map[string]string, DefaultLimits().MaxRows),
	}
	for row := 1; row <= DefaultLimits().MaxRows; row++ {
		id := fmt.Sprintf("%036d", row)
		state.Drafts[id] = DraftMetadata{
			Row:                 row,
			Source:              SourceGeneric,
			ExternalID:          strings.Repeat("x", MaxExternalIDBytes),
			Fingerprint:         strings.Repeat("f", 64),
			Kind:                KindExpense,
			ImportedTransaction: id,
		}
		state.ImportedDrafts[id] = id
	}
	require.NoError(t, store.Save(context.Background(), 1, "book-1", "job-1", state))
	require.LessOrEqual(t, len(repository.payload), financeimportstate.MaxPayloadBytes)

	state.Drafts[fmt.Sprintf("%036d", DefaultLimits().MaxRows+1)] = DraftMetadata{Row: DefaultLimits().MaxRows + 1, Kind: KindExpense}
	require.ErrorIs(t, store.Save(context.Background(), 1, "book-1", "job-1", state), ErrInvalidInput)
}

func TestRepositoryStateStoreSurvivesServiceInstanceBoundary(t *testing.T) {
	repository := &capturingStateRepository{}
	first := NewRepositoryStateStore(repository)
	second := NewRepositoryStateStore(repository)
	state := JobState{
		Source:            SourceGeneric,
		MIMEType:          "text/csv",
		Mapping:           Mapping{OccurredAtColumn: "date", SignedAmountColumn: "amount"},
		DefaultAccountID:  "account-1",
		DefaultCategoryID: "category-1",
		Book:              testBook(),
		Drafts:            map[string]DraftMetadata{"draft-1": {Row: 2, Kind: KindExpense, Fingerprint: "fingerprint"}},
		ImportedDrafts:    map[string]string{"draft-1": "transaction-1"},
	}
	require.NoError(t, first.Save(context.Background(), 7, "book-1", "job-1", state))
	recovered, err := second.Load(context.Background(), 7, "book-1", "job-1")
	require.NoError(t, err)
	require.Equal(t, state.Mapping, recovered.Mapping)
	require.Equal(t, state.Drafts, recovered.Drafts)
	require.Equal(t, state.ImportedDrafts, recovered.ImportedDrafts)
	require.NoError(t, second.Delete(context.Background(), 7, "book-1", "job-1"))
	_, err = first.Load(context.Background(), 7, "book-1", "job-1")
	require.ErrorIs(t, err, ErrStateNotFound)
}

type capturingStateRepository struct {
	payload []byte
	bookID  uint
}

func (r *capturingStateRepository) Load(context.Context, uint, string, string) (financeimportstate.State, error) {
	if len(r.payload) == 0 {
		return financeimportstate.State{}, financeimportstate.ErrNotFound
	}
	return financeimportstate.State{BookID: r.bookID, Payload: append([]byte(nil), r.payload...)}, nil
}

func (r *capturingStateRepository) Save(_ context.Context, _ uint, _, _ string, state financeimportstate.State) error {
	r.bookID = state.BookID
	r.payload = append([]byte(nil), state.Payload...)
	return nil
}

func (r *capturingStateRepository) Delete(context.Context, uint, string, string) error {
	r.payload = nil
	return nil
}
