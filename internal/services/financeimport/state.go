package financeimport

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"

	"github.com/icowan/cardbill/internal/repository/financeimportstate"
)

// DraftMetadata contains import-only fields that are intentionally kept out of
// the shared ingestion draft schema. A production adapter should persist this
// state with the same durability and ownership boundary as the job repository.
type DraftMetadata struct {
	Row                 int
	Source              Source
	ExternalID          string
	Fingerprint         string
	Kind                string
	ImportedTransaction string
}

type JobState struct {
	Source            Source
	MIMEType          string
	SizeBytes         int64
	ObjectPublicID    string
	Mapping           Mapping
	DefaultAccountID  string
	DefaultCategoryID string
	SourceCurrency    string
	Book              BookSettings
	Drafts            map[string]DraftMetadata
	RowErrors         []RowError
	ImportedDrafts    map[string]string
	Stats             Stats
}

type StateStore interface {
	Load(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (JobState, error)
	Save(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, state JobState) error
	Delete(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) error
}

type repositoryStateStore struct {
	repository financeimportstate.Repository
}

func NewRepositoryStateStore(repository financeimportstate.Repository) StateStore {
	if repository == nil {
		return nil
	}
	return &repositoryStateStore{repository: repository}
}

func (s *repositoryStateStore) Load(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (JobState, error) {
	state, err := s.repository.Load(ctx, accountID, bookPublicID, jobPublicID)
	if err != nil {
		if errors.Is(err, financeimportstate.ErrNotFound) {
			return JobState{}, ErrStateNotFound
		}
		return JobState{}, err
	}
	var result JobState
	if err := json.Unmarshal(state.Payload, &result); err != nil {
		return JobState{}, ErrStateNotFound
	}
	if result.Book.InternalID == 0 || result.Book.InternalID != state.BookID || result.Book.PublicID != bookPublicID {
		return JobState{}, ErrStateNotFound
	}
	return cloneJobState(result), nil
}

func (s *repositoryStateStore) Save(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, state JobState) error {
	if state.Book.InternalID == 0 || state.Book.PublicID == "" || state.Book.PublicID != bookPublicID {
		return ErrInvalidInput
	}
	if len(state.Drafts)+len(state.RowErrors) > DefaultLimits().MaxRows || len(state.ImportedDrafts) > len(state.Drafts) {
		return ErrInvalidInput
	}
	payload, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if len(payload) > financeimportstate.MaxPayloadBytes {
		return ErrInvalidInput
	}
	return s.repository.Save(ctx, accountID, bookPublicID, jobPublicID, financeimportstate.State{BookID: state.Book.InternalID, Payload: payload})
}

func (s *repositoryStateStore) Delete(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) error {
	err := s.repository.Delete(ctx, accountID, bookPublicID, jobPublicID)
	if errors.Is(err, financeimportstate.ErrNotFound) {
		return ErrStateNotFound
	}
	return err
}

type MemoryStateStore struct {
	mu     sync.RWMutex
	states map[string]JobState
}

func NewMemoryStateStore() StateStore {
	return &MemoryStateStore{states: make(map[string]JobState)}
}

func (s *MemoryStateStore) Load(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (JobState, error) {
	if err := ctx.Err(); err != nil {
		return JobState{}, err
	}
	s.mu.RLock()
	state, ok := s.states[stateKey(accountID, bookPublicID, jobPublicID)]
	s.mu.RUnlock()
	if !ok {
		return JobState{}, ErrStateNotFound
	}
	return cloneJobState(state), nil
}

func (s *MemoryStateStore) Save(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, state JobState) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if accountID == 0 || bookPublicID == "" || jobPublicID == "" {
		return ErrInvalidInput
	}
	if s.states == nil {
		s.mu.Lock()
		if s.states == nil {
			s.states = make(map[string]JobState)
		}
		s.mu.Unlock()
	}
	s.mu.Lock()
	s.states[stateKey(accountID, bookPublicID, jobPublicID)] = cloneJobState(state)
	s.mu.Unlock()
	return nil
}

func (s *MemoryStateStore) Delete(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.states, stateKey(accountID, bookPublicID, jobPublicID))
	s.mu.Unlock()
	return nil
}

func stateKey(accountID uint, bookPublicID, jobPublicID string) string {
	return strconv.FormatUint(uint64(accountID), 10) + "\x00" + bookPublicID + "\x00" + jobPublicID
}

func cloneJobState(state JobState) JobState {
	clone := state
	clone.Drafts = make(map[string]DraftMetadata, len(state.Drafts))
	for key, value := range state.Drafts {
		clone.Drafts[key] = value
	}
	clone.ImportedDrafts = make(map[string]string, len(state.ImportedDrafts))
	for key, value := range state.ImportedDrafts {
		clone.ImportedDrafts[key] = value
	}
	clone.RowErrors = append([]RowError(nil), state.RowErrors...)
	return clone
}
