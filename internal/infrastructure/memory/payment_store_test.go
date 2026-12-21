package memory

import (
	"errors"
	"testing"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

func TestPaymentStoreSaveAndDuplicate(t *testing.T) {
	store := NewPaymentStore()
	payment, err := domain.NewPayment("DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 50_00, "EUR")
	if err != nil {
		t.Fatalf("NewPayment = %v, want nil", err)
	}
	if err := store.Save(payment); err != nil {
		t.Fatalf("Save = %v, want nil", err)
	}
	if err := store.Save(payment); !errors.Is(err, domain.ErrPaymentExists) {
		t.Errorf("second Save = %v, want ErrPaymentExists", err)
	}
}

func TestPaymentStoreFindByID(t *testing.T) {
	store := NewPaymentStore()
	payment, err := domain.NewPayment("DE89 3704 0044 0532 0130 00", "FR14 2004 1010 0505 0001 3M02 606", "Marie Dupont", 50_00, "EUR")
	if err != nil {
		t.Fatalf("NewPayment = %v, want nil", err)
	}
	if err := store.Save(payment); err != nil {
		t.Fatalf("Save = %v, want nil", err)
	}
	found, err := store.FindByID(payment.PaymentID)
	if err != nil {
		t.Fatalf("FindByID = %v, want nil", err)
	}
	if found.PaymentID != payment.PaymentID || found.AmountCents != 50_00 {
		t.Errorf("FindByID = %+v, want the saved payment", found)
	}
	// The store returns a copy: mutating it must not mutate the store.
	found.Status = domain.PaymentStatusSettled
	again, err := store.FindByID(payment.PaymentID)
	if err != nil {
		t.Fatalf("second FindByID = %v, want nil", err)
	}
	if again.Status != domain.PaymentStatusReceived {
		t.Errorf("stored status = %q, want received (copy isolation)", again.Status)
	}
	if _, err := store.FindByID("does-not-exist"); !errors.Is(err, domain.ErrPaymentNotFound) {
		t.Errorf("FindByID(unknown) = %v, want ErrPaymentNotFound", err)
	}
}
