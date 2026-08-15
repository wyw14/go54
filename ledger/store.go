package ledger

import (
	"sync"
	"example.com/go54/amount"
)

type Store struct {
	mu sync.RWMutex
	items map[string]amount.MoneyEntry
}

func New() *Store { return &Store{items: make(map[string]amount.MoneyEntry)} }

func (s *Store) Save(e amount.MoneyEntry) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (amount.MoneyEntry, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
