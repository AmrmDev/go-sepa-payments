package domain

import (
	"regexp"
	"testing"
)

const (
	testPayerIBAN = "DE89 3704 0044 0532 0130 00"
	testPayeeIBAN = "FR14 2004 1010 0505 0001 3M02 606"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestNewPaymentValid(t *testing.T) {
	payment, err := NewPayment(testPayerIBAN, testPayeeIBAN, "Marie Dupont", 12_345, "EUR")
	if err != nil {
		t.Fatalf("NewPayment = %v, want nil", err)
	}
	if !uuidPattern.MatchString(payment.PaymentID) {
		t.Errorf("PaymentID = %q, want a UUID v4", payment.PaymentID)
	}
	if payment.FromIBAN != "DE89370400440532013000" || payment.ToIBAN != "FR1420041010050500013M02606" {
		t.Errorf("IBANs = %s -> %s, want normalised", payment.FromIBAN, payment.ToIBAN)
	}
	if payment.Status != PaymentStatusReceived || payment.Currency != "EUR" || payment.AmountCents != 12_345 {
		t.Errorf("payment = %+v, want received/EUR/12345", payment)
	}
	if payment.SettledAt != nil || payment.FailureReason != "" {
		t.Errorf("new payment has settled_at/failure_reason set: %+v", payment)
	}
	// The maximum amount is allowed; one cent above it is not.
	if _, err := NewPayment(testPayerIBAN, testPayeeIBAN, "Marie Dupont", MaxPaymentAmountCents, "EUR"); err != nil {
		t.Errorf("NewPayment at the €100,000 limit = %v, want nil", err)
	}
	// Currency is case-insensitive on input, stored uppercase.
	if p, err := NewPayment(testPayerIBAN, testPayeeIBAN, "Marie Dupont", 100, "eur"); err != nil || p.Currency != "EUR" {
		t.Errorf("NewPayment with 'eur' = %v / %v, want EUR", p, err)
	}
}

func TestNewPaymentValidation(t *testing.T) {
	cases := []struct {
		name     string
		from, to string
		payee    string
		amount   int64
		currency string
	}{
		{"invalid payer IBAN", "DE89 3704 0044 0532 0130 01", testPayeeIBAN, "Marie Dupont", 100, "EUR"},
		{"invalid payee IBAN", testPayerIBAN, "FR14 2004 1010 0505 0001 3M02 607", "Marie Dupont", 100, "EUR"},
		{"same IBAN both sides", testPayerIBAN, "DE89370400440532013000", "Marie Dupont", 100, "EUR"},
		{"empty payee name", testPayerIBAN, testPayeeIBAN, "", 100, "EUR"},
		{"blank payee name", testPayerIBAN, testPayeeIBAN, "   ", 100, "EUR"},
		{"zero amount", testPayerIBAN, testPayeeIBAN, "Marie Dupont", 0, "EUR"},
		{"negative amount", testPayerIBAN, testPayeeIBAN, "Marie Dupont", -1, "EUR"},
		{"above the €100,000 limit", testPayerIBAN, testPayeeIBAN, "Marie Dupont", MaxPaymentAmountCents + 1, "EUR"},
		{"non-EUR currency", testPayerIBAN, testPayeeIBAN, "Marie Dupont", 100, "USD"},
		{"empty currency", testPayerIBAN, testPayeeIBAN, "Marie Dupont", 100, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewPayment(tc.from, tc.to, tc.payee, tc.amount, tc.currency); err == nil {
				t.Errorf("NewPayment(%s) = nil, want an error", tc.name)
			}
		})
	}
}
