package memory

import (
	"sync"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// PaymentStore is a thread-safe, in-memory PaymentRepository.
type PaymentStore struct {
	mu       sync.RWMutex
	payments map[string]*domain.Payment
}

// NewPaymentStore creates an empty store.
func NewPaymentStore() *PaymentStore {
	return &PaymentStore{payments: map[string]*domain.Payment{}}
}

// Save stores a new payment, or ErrPaymentExists if the id is taken.
func (s *PaymentStore) Save(payment *domain.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.payments[payment.PaymentID]; ok {
		return domain.ErrPaymentExists
	}
	copy := *payment
	s.payments[payment.PaymentID] = &copy
	return nil
}

// FindByID returns a copy of the stored payment, or
// ErrPaymentNotFound. A copy, so callers cannot mutate the store.
func (s *PaymentStore) FindByID(paymentID string) (*domain.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	payment, ok := s.payments[paymentID]
	if !ok {
		return nil, domain.ErrPaymentNotFound
	}
	copy := *payment
	return &copy, nil
}
