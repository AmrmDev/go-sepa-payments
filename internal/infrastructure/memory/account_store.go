// Package memory provides in-memory repository implementations for
// local development and tests. Nothing here is persisted: the data
// lives only while the process runs. The DynamoDB implementation
// replaces this port-for-port when the worker/ledger work lands.
package memory

import (
	"sync"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// AccountStore is a thread-safe, in-memory AccountRepository.
type AccountStore struct {
	mu       sync.RWMutex
	accounts map[string]*domain.Account
}

// NewAccountStore creates an empty store.
func NewAccountStore() *AccountStore {
	return &AccountStore{accounts: map[string]*domain.Account{}}
}

// Save stores a new account, or ErrAccountExists if the IBAN is taken.
func (s *AccountStore) Save(account *domain.Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[account.IBAN]; ok {
		return domain.ErrAccountExists
	}
	copy := *account
	s.accounts[account.IBAN] = &copy
	return nil
}

// FindByIBAN returns the account for an IBAN, or ErrAccountNotFound.
func (s *AccountStore) FindByIBAN(iban string) (*domain.Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	account, ok := s.accounts[domain.NormalizeIBAN(iban)]
	if !ok {
		return nil, domain.ErrAccountNotFound
	}
	copy := *account
	return &copy, nil
}
