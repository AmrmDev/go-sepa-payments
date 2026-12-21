package application

import (
	"errors"
	"testing"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// fakePaymentRepository is a test double for the payment store.
type fakePaymentRepository struct {
	payments map[string]*domain.Payment
	saveErr  error
}

func newFakePaymentRepository() *fakePaymentRepository {
	return &fakePaymentRepository{payments: map[string]*domain.Payment{}}
}

func (f *fakePaymentRepository) Save(payment *domain.Payment) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	if _, ok := f.payments[payment.PaymentID]; ok {
		return domain.ErrPaymentExists
	}
	f.payments[payment.PaymentID] = payment
	return nil
}

func (f *fakePaymentRepository) FindByID(paymentID string) (*domain.Payment, error) {
	payment, ok := f.payments[paymentID]
	if !ok {
		return nil, domain.ErrPaymentNotFound
	}
	return payment, nil
}

func newPaymentServiceWithAccounts(t *testing.T) (*PaymentService, *fakePaymentRepository) {
	t.Helper()
	accounts := newFakeAccountRepository()
	for _, iban := range []string{"DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606"} {
		account, err := domain.NewAccount(iban, 1_000_000)
		if err != nil {
			t.Fatalf("NewAccount(%s) = %v", iban, err)
		}
		if err := accounts.Save(account); err != nil {
			t.Fatalf("Save(%s) = %v", iban, err)
		}
	}
	payments := newFakePaymentRepository()
	return NewPaymentService(payments, accounts), payments
}

func TestPaymentServiceCreate(t *testing.T) {
	svc, payments := newPaymentServiceWithAccounts(t)
	payment, err := svc.CreatePayment("DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 50_00, "EUR")
	if err != nil {
		t.Fatalf("CreatePayment = %v, want nil", err)
	}
	if payment.Status != domain.PaymentStatusReceived {
		t.Errorf("status = %q, want received", payment.Status)
	}
	if _, ok := payments.payments[payment.PaymentID]; !ok {
		t.Error("payment was not stored")
	}
	// Creating a payment must not move any balance: settlement is
	// the worker's job, not intake's.
	if _, err := svc.CreatePayment("DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 50_00, "EUR"); err != nil {
		t.Fatalf("second CreatePayment = %v, want nil", err)
	}
}

func TestPaymentServiceUnknownAccount(t *testing.T) {
	svc, _ := newPaymentServiceWithAccounts(t)
	// Unknown payer → not found.
	if _, err := svc.CreatePayment("GB29 NWBK 6016 1331 9268 19", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 100, "EUR"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("unknown payer = %v, want ErrAccountNotFound", err)
	}
	// Unknown payee → not found.
	if _, err := svc.CreatePayment("DE89 3704 0044 0532 0130 00", "GB29 NWBK 6016 1331 9268 19", "John Smith", 100, "EUR"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("unknown payee = %v, want ErrAccountNotFound", err)
	}
}

func TestPaymentServiceInvalidAndSaveError(t *testing.T) {
	svc, payments := newPaymentServiceWithAccounts(t)
	if _, err := svc.CreatePayment("DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 0, "EUR"); err == nil {
		t.Error("CreatePayment with zero amount = nil, want an error")
	}
	payments.saveErr = errors.New("store down")
	if _, err := svc.CreatePayment("DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 100, "EUR"); err == nil || err.Error() != "store down" {
		t.Errorf("CreatePayment with failing Save = %v, want 'store down'", err)
	}
}

func TestPaymentServiceGet(t *testing.T) {
	svc, _ := newPaymentServiceWithAccounts(t)
	created, err := svc.CreatePayment("DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 50_00, "EUR")
	if err != nil {
		t.Fatalf("CreatePayment = %v, want nil", err)
	}
	found, err := svc.GetPayment(created.PaymentID)
	if err != nil {
		t.Fatalf("GetPayment = %v, want nil", err)
	}
	if found.PaymentID != created.PaymentID || found.Status != domain.PaymentStatusReceived {
		t.Errorf("GetPayment = %+v, want the created payment in received", found)
	}
	if _, err := svc.GetPayment("does-not-exist"); !errors.Is(err, domain.ErrPaymentNotFound) {
		t.Errorf("GetPayment(unknown) = %v, want ErrPaymentNotFound", err)
	}
}
