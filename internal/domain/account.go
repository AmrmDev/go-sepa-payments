package domain

import (
	"errors"
	"fmt"
	"time"
)

// ErrAccountNotFound is returned when no account exists for an IBAN.
var ErrAccountNotFound = errors.New("account not found")

// ErrAccountExists is returned when creating an account for an IBAN
// that already has one.
var ErrAccountExists = errors.New("account already exists")

// Account is a SEPA account, identified by its IBAN. It mirrors the
// sepa-accounts table in docs/data-model.md: balance in euro cents
// (never float), version for optimistic locking, currency always EUR.
type Account struct {
	IBAN         string    `json:"iban"`
	BalanceCents int64     `json:"balance_cents"`
	Version      int       `json:"version"`
	Currency     string    `json:"currency"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// NewAccount creates an account with a validated IBAN and a
// non-negative initial balance. The IBAN is stored normalised
// (uppercase, no spaces) and the version starts at 1.
func NewAccount(iban string, initialBalanceCents int64) (*Account, error) {
	if err := ValidateIBAN(iban); err != nil {
		return nil, err
	}
	if initialBalanceCents < 0 {
		return nil, fmt.Errorf("account: initial balance %d cents must not be negative", initialBalanceCents)
	}
	now := time.Now().UTC()
	return &Account{
		IBAN:         NormalizeIBAN(iban),
		BalanceCents: initialBalanceCents,
		Version:      1,
		Currency:     "EUR",
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// AccountRepository is the port the application uses to store accounts.
// The in-memory implementation lives in internal/infrastructure/memory
// (local dev and tests); the DynamoDB implementation arrives with the
// worker/ledger work. The domain never imports either one.
type AccountRepository interface {
	Save(account *Account) error
	FindByIBAN(iban string) (*Account, error)
}
