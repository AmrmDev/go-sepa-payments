package domain

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Payment statuses, following the lifecycle in docs/data-model.md §3:
// received → processing → settled / failed. Issue #10 only creates
// payments in `received`; the worker moves them on (issues #15–#18).
const (
	PaymentStatusReceived   = "received"
	PaymentStatusProcessing = "processing"
	PaymentStatusSettled    = "settled"
	PaymentStatusFailed     = "failed"
)

// MaxPaymentAmountCents is the v1 product limit: €100,000
// (docs/sepa-instant-rules.md §3). The scheme cap was removed in the
// 2025 rulebook; this limit is a product choice, not a scheme rule.
const MaxPaymentAmountCents = 10_000_000

// ErrPaymentExists is returned when saving a payment whose id is
// already stored. With UUID ids this should never happen in practice;
// it guards the store all the same.
var ErrPaymentExists = errors.New("payment already exists")

// ErrPaymentNotFound is returned when no payment exists for an id.
var ErrPaymentNotFound = errors.New("payment not found")

// Payment is a SEPA Instant payment. It mirrors the sepa-payments
// table in docs/data-model.md: money in euro cents (never float),
// status starts at `received`, and the balance is NOT moved here —
// settlement is the worker's job (issues #15–#18).
type Payment struct {
	PaymentID     string     `json:"payment_id"`
	FromIBAN      string     `json:"from_iban"`
	ToIBAN        string     `json:"to_iban"`
	PayeeName     string     `json:"payee_name"`
	AmountCents   int64      `json:"amount_cents"`
	Currency      string     `json:"currency"`
	Status        string     `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	SettledAt     *time.Time `json:"settled_at,omitempty"`
	FailureReason string     `json:"failure_reason,omitempty"`
}

// newPaymentID generates a random UUID v4 from crypto/rand, with no
// external dependency. The version (4) and variant bits are set
// explicitly, so the id is a well-formed UUID, not just 16 random bytes.
func newPaymentID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("payment: generating id: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// NewPayment validates a payment and creates it in status `received`.
// Validation, in order: both IBANs, payer ≠ payee, payee name present,
// amount > 0 and ≤ €100,000, currency EUR (case-insensitive on input,
// stored uppercase). IBANs are stored normalised (uppercase, no spaces).
func NewPayment(fromIBAN, toIBAN, payeeName string, amountCents int64, currency string) (*Payment, error) {
	if err := ValidateIBAN(fromIBAN); err != nil {
		return nil, fmt.Errorf("payment: invalid payer IBAN: %w", err)
	}
	if err := ValidateIBAN(toIBAN); err != nil {
		return nil, fmt.Errorf("payment: invalid payee IBAN: %w", err)
	}
	from := NormalizeIBAN(fromIBAN)
	to := NormalizeIBAN(toIBAN)
	if from == to {
		return nil, errors.New("payment: payer and payee IBAN must differ")
	}
	if strings.TrimSpace(payeeName) == "" {
		return nil, errors.New("payment: payee name is required")
	}
	if amountCents <= 0 {
		return nil, fmt.Errorf("payment: amount %d cents must be greater than zero", amountCents)
	}
	if amountCents > MaxPaymentAmountCents {
		return nil, fmt.Errorf("payment: amount %d cents exceeds the €100,000 limit", amountCents)
	}
	if strings.ToUpper(strings.TrimSpace(currency)) != "EUR" {
		return nil, fmt.Errorf("payment: currency %q must be EUR", currency)
	}
	id, err := newPaymentID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	return &Payment{
		PaymentID:   id,
		FromIBAN:    from,
		ToIBAN:      to,
		PayeeName:   payeeName,
		AmountCents: amountCents,
		Currency:    "EUR",
		Status:      PaymentStatusReceived,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// PaymentRepository is the port the application uses to store payments.
// The in-memory implementation lives in internal/infrastructure/memory
// (local dev and tests); the DynamoDB implementation arrives with the
// worker/ledger work and maps FindByID to a GetItem by payment_id
// (docs/data-model.md §6).
type PaymentRepository interface {
	Save(payment *Payment) error
	FindByID(paymentID string) (*Payment, error)
}
