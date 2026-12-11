package memory

import (
	"errors"
	"testing"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

func TestAccountStoreSaveAndFind(t *testing.T) {
	store := NewAccountStore()

	account, err := domain.NewAccount("DE89 3704 0044 0532 0130 00", 1_000_000_000)
	if err != nil {
		t.Fatalf("NewAccount = %v, want nil", err)
	}
	if err := store.Save(account); err != nil {
		t.Fatalf("Save = %v, want nil", err)
	}
	// Lookup works with a spaced, lowercase IBAN too.
	got, err := store.FindByIBAN("de89 3704 0044 0532 0130 00")
	if err != nil {
		t.Fatalf("FindByIBAN = %v, want nil", err)
	}
	if got.IBAN != account.IBAN || got.BalanceCents != 1_000_000_000 {
		t.Errorf("FindByIBAN = %+v, want the account just saved", got)
	}
	// The store returns a copy: mutating the result must not corrupt it.
	got.BalanceCents = 0
	again, err := store.FindByIBAN("DE89370400440532013000")
	if err != nil {
		t.Fatalf("FindByIBAN again = %v, want nil", err)
	}
	if again.BalanceCents != 1_000_000_000 {
		t.Errorf("stored balance changed to %d, want 1000000000", again.BalanceCents)
	}
}

func TestAccountStoreDuplicateAndMissing(t *testing.T) {
	store := NewAccountStore()
	account, _ := domain.NewAccount("DE89 3704 0044 0532 0130 00", 0)
	if err := store.Save(account); err != nil {
		t.Fatalf("first Save = %v, want nil", err)
	}
	if err := store.Save(account); !errors.Is(err, domain.ErrAccountExists) {
		t.Errorf("second Save = %v, want ErrAccountExists", err)
	}
	if _, err := store.FindByIBAN("FR1420041010050500013M02606"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("FindByIBAN missing = %v, want ErrAccountNotFound", err)
	}
}
