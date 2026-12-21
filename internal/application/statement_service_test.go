package application

import (
	"errors"
	"testing"
	"time"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// fakeLedgerRepository is a test double for the ledger store.
type fakeLedgerRepository struct {
	entries map[string][]*domain.LedgerEntry
	listErr error
}

func newFakeLedgerRepository() *fakeLedgerRepository {
	return &fakeLedgerRepository{entries: map[string][]*domain.LedgerEntry{}}
}

func (f *fakeLedgerRepository) Append(entry *domain.LedgerEntry) error {
	f.entries[entry.IBAN] = append(f.entries[entry.IBAN], entry)
	return nil
}

func (f *fakeLedgerRepository) ListByIBAN(iban string) ([]*domain.LedgerEntry, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.entries[iban], nil
}

func newStatementServiceWithAccount(t *testing.T) (*StatementService, *fakeLedgerRepository) {
	t.Helper()
	accounts := newFakeAccountRepository()
	account, err := domain.NewAccount("DE89 3704 0044 0532 0130 00", 1_000_00)
	if err != nil {
		t.Fatalf("NewAccount = %v, want nil", err)
	}
	if err := accounts.Save(account); err != nil {
		t.Fatalf("Save = %v, want nil", err)
	}
	ledger := newFakeLedgerRepository()
	return NewStatementService(accounts, ledger), ledger
}

func TestStatementServiceEmptyAndEntries(t *testing.T) {
	svc, ledger := newStatementServiceWithAccount(t)

	// No settled payments yet: an empty, non-nil statement.
	entries, err := svc.GetStatement("DE89 3704 0044 0532 0130 00")
	if err != nil {
		t.Fatalf("GetStatement = %v, want nil", err)
	}
	if entries == nil || len(entries) != 0 {
		t.Errorf("GetStatement = %v, want empty non-nil list", entries)
	}

	entry := &domain.LedgerEntry{
		IBAN:              "DE89370400440532013000",
		PaymentID:         "p1",
		AmountCents:       -50_00,
		BalanceAfterCents: 950_00,
		CounterpartyIBAN:  "FR1420041010050500013M02606",
		Type:              domain.LedgerEntryDebit,
		CreatedAt:         time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC),
	}
	if err := ledger.Append(entry); err != nil {
		t.Fatalf("Append = %v, want nil", err)
	}
	entries, err = svc.GetStatement("DE89370400440532013000")
	if err != nil {
		t.Fatalf("GetStatement with entry = %v, want nil", err)
	}
	if len(entries) != 1 || entries[0].PaymentID != "p1" {
		t.Errorf("GetStatement = %v, want the one debit entry", entries)
	}
}

func TestStatementServiceInvalidUnknownAndListError(t *testing.T) {
	svc, ledger := newStatementServiceWithAccount(t)
	if _, err := svc.GetStatement("not-an-iban"); err == nil {
		t.Error("GetStatement(invalid IBAN) = nil, want a validation error")
	}
	if _, err := svc.GetStatement("GB29 NWBK 6016 1331 9268 19"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("GetStatement(unknown) = %v, want ErrAccountNotFound", err)
	}
	ledger.listErr = errors.New("store unavailable")
	if _, err := svc.GetStatement("DE89370400440532013000"); err == nil {
		t.Error("GetStatement(list error) = nil, want the store error")
	}
}
