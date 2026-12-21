package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AmrmDev/go-sepa-payments/internal/application"
	"github.com/AmrmDev/go-sepa-payments/internal/infrastructure/memory"
)

func TestSeedTestAccounts(t *testing.T) {
	svc := application.NewAccountService(memory.NewAccountStore())
	if err := seedTestAccounts(svc); err != nil {
		t.Fatalf("seedTestAccounts = %v, want nil", err)
	}
	payer, err := svc.GetAccount("DE89370400440532013000")
	if err != nil {
		t.Fatalf("seeded payer not found: %v", err)
	}
	if payer.BalanceCents != 1_000_000_000 {
		t.Errorf("seeded payer balance = %d, want 1000000000", payer.BalanceCents)
	}
	if _, err := svc.GetAccount("FR1420041010050500013M02606"); err != nil {
		t.Errorf("seeded payee not found: %v", err)
	}

	// Seeding twice must fail: the accounts already exist.
	if err := seedTestAccounts(svc); err == nil {
		t.Error("second seedTestAccounts = nil, want a duplicate error")
	}
}

func TestRunInvalidAddr(t *testing.T) {
	// An unusable address makes ListenAndServe fail immediately,
	// which covers run's wiring and server-start path.
	if err := run("127.0.0.1:99999"); err == nil {
		t.Error("run with an invalid port = nil, want an error")
	}
}

func TestBuildMuxHealthAndSeededAccount(t *testing.T) {
	accountStore := memory.NewAccountStore()
	svc := application.NewAccountService(accountStore)
	if err := seedTestAccounts(svc); err != nil {
		t.Fatalf("seedTestAccounts = %v, want nil", err)
	}
	paymentService := application.NewPaymentService(memory.NewPaymentStore(), accountStore)
	statementService := application.NewStatementService(accountStore, memory.NewLedgerStore())
	mux := buildMux(svc, paymentService, statementService)

	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /health = %d, want 200", rec.Code)
	}

	req = httptest.NewRequest("GET", "/accounts/DE89370400440532013000", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET seeded account = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	// The payments route is wired too: a payment between the seeded
	// accounts is accepted with 202.
	body := `{"from_iban":"DE89 3704 0044 0532 0130 00","to_iban":"FR14 2004 1010 0505 0001 3M02 606","payee_name":"Marie Dupont","amount_cents":5000,"currency":"EUR"}`
	req = httptest.NewRequest("POST", "/payments", strings.NewReader(body))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Errorf("POST /payments = %d, want 202: %s", rec.Code, rec.Body.String())
	}

	// Issue #11 routes are wired: statement of a seeded account is
	// 200 (empty until settlement), unknown payment id is 404.
	req = httptest.NewRequest("GET", "/accounts/DE89370400440532013000/statement", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET statement = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest("GET", "/payments/does-not-exist", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /payments/unknown = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}
