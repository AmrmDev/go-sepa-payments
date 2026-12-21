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

func newPaymentTestServer() *http.ServeMux {
	accountStore := memory.NewAccountStore()
	accountService := application.NewAccountService(accountStore)
	// The seeded accounts from issue #9, created through the use case.
	for _, seed := range []struct {
		iban    string
		balance int64
	}{
		{"DE89 3704 0044 0532 0130 00", 1_000_000_000},
		{"FR14 2004 1010 0505 0001 3M02 606", 0},
	} {
		if _, err := accountService.CreateAccount(seed.iban, seed.balance); err != nil {
			panic(err)
		}
	}
	paymentService := application.NewPaymentService(memory.NewPaymentStore(), accountStore)
	h := NewPaymentHandler(paymentService)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /payments", h.CreatePayment)
	mux.HandleFunc("GET /payments/{id}", h.GetPayment)
	return mux
}

func postPayment(t *testing.T, mux *http.ServeMux, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/payments", bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func validPaymentBody() map[string]any {
	return map[string]any{
		"from_iban":    "DE89 3704 0044 0532 0130 00",
		"to_iban":      "FR14 2004 1010 0505 0001 3M02 606",
		"payee_name":   "Marie Dupont",
		"amount_cents": 50_00,
		"currency":     "EUR",
	}
}

func TestPaymentHandlerCreate(t *testing.T) {
	mux := newPaymentTestServer()
	rec := postPayment(t, mux, validPaymentBody())
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /payments = %d, want 202: %s", rec.Code, rec.Body.String())
	}
	var payment domain.Payment
	if err := json.NewDecoder(rec.Body).Decode(&payment); err != nil {
		t.Fatalf("decoding created payment: %v", err)
	}
	if payment.PaymentID == "" || payment.Status != "received" || payment.AmountCents != 50_00 {
		t.Errorf("payment = %+v, want a received payment of 5000 cents", payment)
	}
}

func TestPaymentHandlerErrors(t *testing.T) {
	mux := newPaymentTestServer()

	// Malformed JSON → 400.
	req := httptest.NewRequest("POST", "/payments", bytes.NewReader([]byte("{not json")))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("malformed JSON POST = %d, want 400", rec.Code)
	}

	cases := []struct {
		name string
		body map[string]any
		want int
	}{
		{"invalid payer IBAN", map[string]any{"from_iban": "DE89 3704 0044 0532 0130 01", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 100, "currency": "EUR"}, http.StatusBadRequest},
		{"same IBAN both sides", map[string]any{"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "DE89370400440532013000", "payee_name": "Marie Dupont", "amount_cents": 100, "currency": "EUR"}, http.StatusBadRequest},
		{"zero amount", map[string]any{"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 0, "currency": "EUR"}, http.StatusBadRequest},
		{"above €100,000", map[string]any{"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 10_000_001, "currency": "EUR"}, http.StatusBadRequest},
		{"non-EUR currency", map[string]any{"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 100, "currency": "USD"}, http.StatusBadRequest},
		{"unknown payer account", map[string]any{"from_iban": "GB29 NWBK 6016 1331 9268 19", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 100, "currency": "EUR"}, http.StatusNotFound},
		{"unknown payee account", map[string]any{"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "GB29 NWBK 6016 1331 9268 19", "payee_name": "John Smith", "amount_cents": 100, "currency": "EUR"}, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := postPayment(t, mux, tc.body)
			if rec.Code != tc.want {
				t.Errorf("POST /payments (%s) = %d, want %d: %s", tc.name, rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestPaymentHandlerGet(t *testing.T) {
	mux := newPaymentTestServer()
	rec := postPayment(t, mux, validPaymentBody())
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /payments = %d, want 202: %s", rec.Code, rec.Body.String())
	}
	var created domain.Payment
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decoding created payment: %v", err)
	}

	req := httptest.NewRequest("GET", "/payments/"+created.PaymentID, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /payments/{id} = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var found domain.Payment
	if err := json.NewDecoder(rec.Body).Decode(&found); err != nil {
		t.Fatalf("decoding found payment: %v", err)
	}
	if found.PaymentID != created.PaymentID || found.Status != domain.PaymentStatusReceived {
		t.Errorf("GET /payments/{id} = %+v, want the created payment in received", found)
	}

	req = httptest.NewRequest("GET", "/payments/does-not-exist", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /payments/unknown = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}
