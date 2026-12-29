package session

import (
	"iter"
	"sync"
	"time"

	adksession "google.golang.org/adk/session"
)

// localSession 实现 session.Session 接口的内存结构体，映射到 chat_conversations 表。
type localSession struct {
	mu sync.RWMutex

	id        string // ChatConversation.UUID
	appName   string
	userID    string
	events    []*adksession.Event
	state     map[string]any
	updatedAt time.Time
}

func (s *localSession) ID() string      { return s.id }
func (s *localSession) AppName() string { return s.appName }
func (s *localSession) UserID() string  { return s.userID }

func (s *localSession) State() adksession.State {
	return &localState{mu: &s.mu, state: s.state}
}

func (s *localSession) Events() adksession.Events {
	return localEvents(s.events)
}

func (s *localSession) LastUpdateTime() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.updatedAt
}

// localState 实现 session.State 接口。
type localState struct {
	mu    *sync.RWMutex
	state map[string]any
}

func (s *localState) Get(key string) (any, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.state[key]
	if !ok {
		return nil, adksession.ErrStateKeyNotExist
	}
	return val, nil
}

func (s *localState) Set(key string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state[key] = value
	return nil
}

func (s *localState) All() iter.Seq2[string, any] {
	return func(yield func(string, any) bool) {
		s.mu.RLock()
		for k, v := range s.state {
			s.mu.RUnlock()
			if !yield(k, v) {
				return
			}
			s.mu.RLock()
		}
		s.mu.RUnlock()
	}
}

// localEvents 实现 session.Events 接口。
type localEvents []*adksession.Event

func (e localEvents) All() iter.Seq[*adksession.Event] {
	return func(yield func(*adksession.Event) bool) {
		for _, event := range e {
			if !yield(event) {
				return
			}
		}
	}
}

func (e localEvents) Len() int { return len(e) }

func (e localEvents) At(i int) *adksession.Event {
	if i >= 0 && i < len(e) {
		return e[i]
	}
	return nil
}

var _ adksession.Session = (*localSession)(nil)
