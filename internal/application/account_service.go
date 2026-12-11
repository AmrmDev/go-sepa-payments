// Package application holds the use cases of the SEPA Instant
// payments backend. It depends on the domain (rules and repository
// ports) and on nothing else — no HTTP, no AWS, no database driver.
package application

import (
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// AccountService is the use case for creating and reading accounts
// (issue #9). It validates through the domain and persists through
// the repository port, so the same service works with the in-memory
// store today and with DynamoDB tomorrow.
type AccountService struct {
	repo domain.AccountRepository
}

// NewAccountService creates the service with any AccountRepository.
func NewAccountService(repo domain.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

// CreateAccount validates the IBAN and the initial balance, rejects
// a duplicate IBAN, and stores the new account.
func (s *AccountService) CreateAccount(iban string, initialBalanceCents int64) (*domain.Account, error) {
	account, err := domain.NewAccount(iban, initialBalanceCents)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.FindByIBAN(account.IBAN); err == nil {
		return nil, domain.ErrAccountExists
	} else if err != domain.ErrAccountNotFound {
		return nil, err
	}
	if err := s.repo.Save(account); err != nil {
		return nil, err
	}
	return account, nil
}

// GetAccount returns the account for an IBAN, or
// domain.ErrAccountNotFound. An invalid IBAN is a validation error,
// not a "not found".
func (s *AccountService) GetAccount(iban string) (*domain.Account, error) {
	if err := domain.ValidateIBAN(iban); err != nil {
		return nil, err
	}
	return s.repo.FindByIBAN(domain.NormalizeIBAN(iban))
}
