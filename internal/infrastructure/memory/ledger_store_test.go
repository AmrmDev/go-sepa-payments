package memory

import (
	"testing"
	"time"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

func TestLedgerStoreAppendAndListNewestFirst(t *testing.T) {
	store := NewLedgerStore()
	iban := "DE89370400440532013000"
	base := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	entries := []*domain.LedgerEntry{
		{IBAN: iban, PaymentID: "p1", AmountCents: -50_00, BalanceAfterCents: 950_00, CounterpartyIBAN: "FR1420041010050500013M02606", Type: domain.LedgerEntryDebit, CreatedAt: base},
		{IBAN: iban, PaymentID: "p2", AmountCents: 20_00, BalanceAfterCents: 970_00, CounterpartyIBAN: "FR1420041010050500013M02606", Type: domain.LedgerEntryCredit, CreatedAt: base.Add(time.Minute)},
		{IBAN: "FR1420041010050500013M02606", PaymentID: "p1", AmountCents: 50_00, BalanceAfterCents: 50_00, CounterpartyIBAN: iban, Type: domain.LedgerEntryCredit, CreatedAt: base},
	}
	for _, entry := range entries {
		if err := store.Append(entry); err != nil {
			t.Fatalf("Append(%s) = %v, want nil", entry.PaymentID, err)
		}
	}

	listed, err := store.ListByIBAN(iban)
	if err != nil {
		t.Fatalf("ListByIBAN = %v, want nil", err)
	}
	if len(listed) != 2 {
		t.Fatalf("ListByIBAN returned %d entries, want 2 (other account excluded)", len(listed))
	}
	if listed[0].PaymentID != "p2" || listed[1].PaymentID != "p1" {
		t.Errorf("order = %s, %s; want newest first p2, p1", listed[0].PaymentID, listed[1].PaymentID)
	}

	// Copies: mutating a returned entry must not mutate the store.
	listed[0].AmountCents = 0
	again, err := store.ListByIBAN(iban)
	if err != nil {
		t.Fatalf("second ListByIBAN = %v, want nil", err)
	}
	if again[0].AmountCents != 20_00 {
		t.Errorf("stored amount = %d, want 2000 (copy isolation)", again[0].AmountCents)
	}

	// No entries is an empty list, not an error.
	empty, err := store.ListByIBAN("GB29NWBK60161331926819")
	if err != nil {
		t.Fatalf("ListByIBAN(empty) = %v, want nil", err)
	}
	if len(empty) != 0 {
		t.Errorf("ListByIBAN(empty) = %d entries, want 0", len(empty))
	}
}
