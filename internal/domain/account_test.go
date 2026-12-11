package domain

import "testing"

func TestNewAccount(t *testing.T) {
	acc, err := NewAccount("DE89 3704 0044 0532 0130 00", 1_000_000_000)
	if err != nil {
		t.Fatalf("NewAccount = %v, want nil", err)
	}
	if acc.IBAN != "DE89370400440532013000" {
		t.Errorf("IBAN = %q, want normalised DE89370400440532013000", acc.IBAN)
	}
	if acc.BalanceCents != 1_000_000_000 {
		t.Errorf("BalanceCents = %d, want 1000000000", acc.BalanceCents)
	}
	if acc.Version != 1 {
		t.Errorf("Version = %d, want 1", acc.Version)
	}
	if acc.Currency != "EUR" {
		t.Errorf("Currency = %q, want EUR", acc.Currency)
	}
	if acc.CreatedAt.IsZero() || acc.UpdatedAt.IsZero() {
		t.Error("CreatedAt/UpdatedAt must be set")
	}
}

func TestNewAccountZeroBalance(t *testing.T) {
	if _, err := NewAccount("FR14 2004 1010 0505 0001 3M02 606", 0); err != nil {
		t.Errorf("zero initial balance must be allowed, got %v", err)
	}
}

func TestNewAccountInvalid(t *testing.T) {
	cases := []struct {
		name    string
		iban    string
		balance int64
	}{
		{"invalid IBAN", "DE89 3704 0044 0532 0130 01", 0},
		{"empty IBAN", "", 0},
		{"negative balance", "DE89 3704 0044 0532 0130 00", -1},
	}
	for _, c := range cases {
		if _, err := NewAccount(c.iban, c.balance); err == nil {
			t.Errorf("%s: NewAccount = nil error, want an error", c.name)
		}
	}
}
