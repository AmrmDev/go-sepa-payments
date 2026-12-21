package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AmrmDev/go-sepa-payments/internal/application"
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
	"github.com/AmrmDev/go-sepa-payments/internal/infrastructure/memory"
)

func newStatementTestServer(t *testing.T) (*http.ServeMux, *memory.LedgerStore) {
	t.Helper()
	accountStore := memory.NewAccountStore()
	accountService := application.NewAccountService(accountStore)
	if _, err := accountService.CreateAccount("DE89 3704 0044 0532 0130 00", 1_000_00); err != nil {
		t.Fatalf("CreateAccount = %v, want nil", err)
	}
	ledgerStore := memory.NewLedgerStore()
	h := NewStatementHandler(application.NewStatementService(accountStore, ledgerStore))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /accounts/{iban}/statement", h.GetStatement)
	return mux, ledgerStore
}

func TestStatementHandlerEmptyThenEntries(t *testing.T) {
	mux, ledgerStore := newStatementTestServer(t)

	// No settled payments yet: 200 with an empty entries list, not null.
	req := httptest.NewRequest("GET", "/accounts/DE89370400440532013000/statement", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET statement = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var empty statementResponse
	if err := json.NewDecoder(rec.Body).Decode(&empty); err != nil {
		t.Fatalf("decoding statement: %v", err)
	}
	if empty.IBAN != "DE89370400440532013000" || empty.Entries == nil || len(empty.Entries) != 0 {
		t.Errorf("statement = %+v, want normalised IBAN and empty entries", empty)
	}

	// Simulate a settlement entry (written by the worker in #16/#19).
	entry := &domain.LedgerEntry{
		IBAN:              "DE89370400440532013000",
		PaymentID:         "p1",
		AmountCents:       -50_00,
		BalanceAfterCents: 950_00,
		CounterpartyIBAN:  "FR1420041010050500013M02606",
		Type:              domain.LedgerEntryDebit,
		CreatedAt:         time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC),
	}
	if err := ledgerStore.Append(entry); err != nil {
		t.Fatalf("Append = %v, want nil", err)
	}
	req = httptest.NewRequest("GET", "/accounts/DE89370400440532013000/statement", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET statement with entry = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var withEntry statementResponse
	if err := json.NewDecoder(rec.Body).Decode(&withEntry); err != nil {
		t.Fatalf("decoding statement: %v", err)
	}
	if len(withEntry.Entries) != 1 || withEntry.Entries[0].Type != domain.LedgerEntryDebit || withEntry.Entries[0].AmountCents != -50_00 {
		t.Errorf("statement entries = %+v, want the one debit of -5000", withEntry.Entries)
	}
}

func TestStatementHandlerErrors(t *testing.T) {
	mux, _ := newStatementTestServer(t)

	req := httptest.NewRequest("GET", "/accounts/not-an-iban/statement", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("GET statement invalid IBAN = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest("GET", "/accounts/GB29NWBK60161331926819/statement", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET statement unknown account = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}
