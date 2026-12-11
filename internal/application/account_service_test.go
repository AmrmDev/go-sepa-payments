package application

import (
	"errors"
	"sync"
	"testing"

	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// fakeAccountRepository is a test double, not the production store:
// the service must work with any AccountRepository.
type fakeAccountRepository struct {
	mu       sync.Mutex
	accounts map[string]*domain.Account
}

func newFakeAccountRepository() *fakeAccountRepository {
	return &fakeAccountRepository{accounts: map[string]*domain.Account{}}
}

func (f *fakeAccountRepository) Save(account *domain.Account) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.accounts[account.IBAN]; ok {
		return domain.ErrAccountExists
	}
	f.accounts[account.IBAN] = account
	return nil
}

func (f *fakeAccountRepository) FindByIBAN(iban string) (*domain.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	account, ok := f.accounts[domain.NormalizeIBAN(iban)]
	if !ok {
		return nil, domain.ErrAccountNotFound
	}
	return account, nil
}

func TestAccountServiceCreateAndGet(t *testing.T) {
	svc := NewAccountService(newFakeAccountRepository())

	created, err := svc.CreateAccount("DE89 3704 0044 0532 0130 00", 1_000_000_000)
	if err != nil {
		t.Fatalf("CreateAccount = %v, want nil", err)
	}
	got, err := svc.GetAccount("DE89370400440532013000")
	if err != nil {
		t.Fatalf("GetAccount = %v, want nil", err)
	}
	if got.IBAN != created.IBAN || got.BalanceCents != 1_000_000_000 {
		t.Errorf("GetAccount = %+v, want the account just created", got)
	}
}

func TestAccountServiceDuplicate(t *testing.T) {
	svc := NewAccountService(newFakeAccountRepository())
	if _, err := svc.CreateAccount("DE89 3704 0044 0532 0130 00", 0); err != nil {
		t.Fatalf("first CreateAccount = %v, want nil", err)
	}
	if _, err := svc.CreateAccount("DE89370400440532013000", 0); !errors.Is(err, domain.ErrAccountExists) {
		t.Errorf("second CreateAccount = %v, want ErrAccountExists", err)
	}
}

// failingAccountRepository simulates a store that fails, so the
// service's error-propagation branches are covered too.
type failingAccountRepository struct {
	findErr error
	saveErr error
}

func (f *failingAccountRepository) Save(_ *domain.Account) error {
	return f.saveErr
}

func (f *failingAccountRepository) FindByIBAN(_ string) (*domain.Account, error) {
	return nil, f.findErr
}

func TestAccountServiceRepositoryErrors(t *testing.T) {
	// A FindByIBAN error other than "not found" must be propagated,
	// not mistaken for "account does not exist".
	svc := NewAccountService(&failingAccountRepository{findErr: errors.New("store down")})
	if _, err := svc.CreateAccount("DE89 3704 0044 0532 0130 00", 0); err == nil || err.Error() != "store down" {
		t.Errorf("CreateAccount with failing Find = %v, want 'store down'", err)
	}

	// A Save error must be propagated as well.
	svc = NewAccountService(&failingAccountRepository{findErr: domain.ErrAccountNotFound, saveErr: errors.New("store down")})
	if _, err := svc.CreateAccount("DE89 3704 0044 0532 0130 00", 0); err == nil || err.Error() != "store down" {
		t.Errorf("CreateAccount with failing Save = %v, want 'store down'", err)
	}
}

func TestAccountServiceInvalidAndNotFound(t *testing.T) {
	svc := NewAccountService(newFakeAccountRepository())
	if _, err := svc.CreateAccount("DE89 3704 0044 0532 0130 01", 0); err == nil {
		t.Error("CreateAccount with invalid IBAN = nil, want an error")
	}
	if _, err := svc.GetAccount("DE89 3704 0044 0532 0130 00"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("GetAccount missing = %v, want ErrAccountNotFound", err)
	}
	if _, err := svc.GetAccount("not-an-iban"); err == nil {
		t.Error("GetAccount with invalid IBAN = nil, want an error")
	}
}
