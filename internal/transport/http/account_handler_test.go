package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AmrmDev/go-sepa-payments/internal/application"
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
	"github.com/AmrmDev/go-sepa-payments/internal/infrastructure/memory"
)

func newTestServer() *http.ServeMux {
	store := memory.NewAccountStore()
	svc := application.NewAccountService(store)
	h := NewAccountHandler(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", h.CreateAccount)
	mux.HandleFunc("GET /accounts/{iban}", h.GetAccount)
	return mux
}

func TestAccountHandlerCreateAndGet(t *testing.T) {
	mux := newTestServer()

	body, _ := json.Marshal(map[string]any{
		"iban":                  "DE89 3704 0044 0532 0130 00",
		"initial_balance_cents": 1_000_000_000,
	})
	req := httptest.NewRequest("POST", "/accounts", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /accounts = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var created domain.Account
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decoding created account: %v", err)
	}
	if created.IBAN != "DE89370400440532013000" || created.BalanceCents != 1_000_000_000 {
		t.Errorf("created = %+v, want IBAN DE89370400440532013000 with 1000000000 cents", created)
	}

	req = httptest.NewRequest("GET", "/accounts/DE89370400440532013000", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /accounts/{iban} = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

func TestAccountHandlerErrors(t *testing.T) {
	mux := newTestServer()

	// Invalid IBAN → 400.
	body, _ := json.Marshal(map[string]any{"iban": "DE89 3704 0044 0532 0130 01", "initial_balance_cents": 0})
	req := httptest.NewRequest("POST", "/accounts", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid IBAN POST = %d, want 400", rec.Code)
	}

	// Malformed JSON → 400.
	req = httptest.NewRequest("POST", "/accounts", bytes.NewReader([]byte("{not json")))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("malformed JSON POST = %d, want 400", rec.Code)
	}

	// Invalid IBAN on GET → 400 (not 404: the IBAN itself is invalid).
	req = httptest.NewRequest("GET", "/accounts/not-an-iban", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid IBAN GET = %d, want 400", rec.Code)
	}

	// Missing account → 404.
	req = httptest.NewRequest("GET", "/accounts/DE89370400440532013000", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing account GET = %d, want 404", rec.Code)
	}

	// Duplicate → 409.
	body, _ = json.Marshal(map[string]any{"iban": "DE89 3704 0044 0532 0130 00", "initial_balance_cents": 0})
	for _, want := range []int{http.StatusCreated, http.StatusConflict} {
		req = httptest.NewRequest("POST", "/accounts", bytes.NewReader(body))
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("duplicate POST = %d, want %d", rec.Code, want)
		}
	}
}
