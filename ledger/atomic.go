package ledger

import (
	"errors"
	"example.com/go54/amount"
)

var ErrNotFound = errors.New("moneycalc item not found")

func (s *Store) Update(id string, fn func(*amount.MoneyEntry) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { return err }
	s.items[id] = work.Clone()
	return nil
}
