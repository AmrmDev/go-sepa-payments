package memory

import (
	"sort"
	"sync"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// LedgerStore is a thread-safe, in-memory LedgerRepository. Entries
// are append-only, mirroring the sepa-ledger-entries table
// (docs/data-model.md §5): settlement appends (issues #16/#19), the
// statement reads newest first (issue #11).
type LedgerStore struct {
	mu      sync.RWMutex
	entries map[string][]*domain.LedgerEntry
}

// NewLedgerStore creates an empty store.
func NewLedgerStore() *LedgerStore {
	return &LedgerStore{entries: map[string][]*domain.LedgerEntry{}}
}

// Append adds one entry to an account's statement. It never updates
// or deletes an existing entry.
func (s *LedgerStore) Append(entry *domain.LedgerEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := *entry
	s.entries[entry.IBAN] = append(s.entries[entry.IBAN], &copy)
	return nil
}

// ListByIBAN returns copies of the account's entries, newest first
// (by CreatedAt, then PaymentID for a stable order). An account with
// no entries returns an empty list, not an error.
func (s *LedgerStore) ListByIBAN(iban string) ([]*domain.LedgerEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stored := s.entries[iban]
	entries := make([]*domain.LedgerEntry, 0, len(stored))
	for _, entry := range stored {
		copy := *entry
		entries = append(entries, &copy)
	}
	sort.Slice(entries, func(i, j int) bool {
		if !entries[i].CreatedAt.Equal(entries[j].CreatedAt) {
			return entries[i].CreatedAt.After(entries[j].CreatedAt)
		}
		return entries[i].PaymentID > entries[j].PaymentID
	})
	return entries, nil
}
