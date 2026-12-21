package application

import (
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// StatementService is the use case for reading an account statement
// (issue #11): the ledger entries of one account, newest first.
//
// The statement reads ledger entries only (docs/data-model.md §5).
// Entries are written by settlement (issues #16 and #19), so until
// the worker exists every statement is empty. That is the honest
// answer: a payment in status `received` has not moved money yet and
// does not belong on a statement.
type StatementService struct {
	accounts domain.AccountRepository
	ledger   domain.LedgerRepository
}

// NewStatementService creates the service with any AccountRepository
// and LedgerRepository.
func NewStatementService(accounts domain.AccountRepository, ledger domain.LedgerRepository) *StatementService {
	return &StatementService{accounts: accounts, ledger: ledger}
}

// GetStatement returns the statement entries for an IBAN, newest
// first. An invalid IBAN is a validation error, an unknown account is
// domain.ErrAccountNotFound, and an account with no settled payments
// returns an empty (non-nil) list.
func (s *StatementService) GetStatement(iban string) ([]*domain.LedgerEntry, error) {
	if err := domain.ValidateIBAN(iban); err != nil {
		return nil, err
	}
	normalised := domain.NormalizeIBAN(iban)
	if _, err := s.accounts.FindByIBAN(normalised); err != nil {
		return nil, err
	}
	entries, err := s.ledger.ListByIBAN(normalised)
	if err != nil {
		return nil, err
	}
	if entries == nil {
		entries = []*domain.LedgerEntry{}
	}
	return entries, nil
}
