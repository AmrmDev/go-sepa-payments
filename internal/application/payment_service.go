package application

import (
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// PaymentService is the use case for creating payments (issue #10)
// and reading them back (issue #11). It validates through the domain,
// checks that both accounts exist, and stores the payment in status
// `received`.
//
// What it deliberately does NOT do yet: idempotency (issues #12–#14),
// publishing to SQS (#15) or settlement (#16). A payment created here
// is recorded and accepted; the worker settles it later. That keeps
// each issue reviewable on its own.
type PaymentService struct {
	payments domain.PaymentRepository
	accounts domain.AccountRepository
}

// NewPaymentService creates the service with any PaymentRepository
// and AccountRepository.
func NewPaymentService(payments domain.PaymentRepository, accounts domain.AccountRepository) *PaymentService {
	return &PaymentService{payments: payments, accounts: accounts}
}

// CreatePayment validates the payment, rejects it when the payer or
// the payee account does not exist, and stores it as `received`.
// A payment from or to an unknown account is rejected at intake
// (domain.ErrAccountNotFound), so no orphan payment is ever created.
func (s *PaymentService) CreatePayment(fromIBAN, toIBAN, payeeName string, amountCents int64, currency string) (*domain.Payment, error) {
	payment, err := domain.NewPayment(fromIBAN, toIBAN, payeeName, amountCents, currency)
	if err != nil {
		return nil, err
	}
	if _, err := s.accounts.FindByIBAN(payment.FromIBAN); err != nil {
		return nil, err
	}
	if _, err := s.accounts.FindByIBAN(payment.ToIBAN); err != nil {
		return nil, err
	}
	if err := s.payments.Save(payment); err != nil {
		return nil, err
	}
	return payment, nil
}

// GetPayment returns the payment for an id, or
// domain.ErrPaymentNotFound. This is how a client follows the status
// lifecycle (received → processing → settled/failed) after the 202
// from CreatePayment.
func (s *PaymentService) GetPayment(paymentID string) (*domain.Payment, error) {
	return s.payments.FindByID(paymentID)
}
