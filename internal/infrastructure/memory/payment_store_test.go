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
