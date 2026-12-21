package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/AmrmDev/go-sepa-payments/internal/application"
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// PaymentHandler serves POST /payments and GET /payments/{id}.
type PaymentHandler struct {
	service *application.PaymentService
}

// NewPaymentHandler creates the handler with its use case.
func NewPaymentHandler(service *application.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

type createPaymentRequest struct {
	FromIBAN    string `json:"from_iban"`
	ToIBAN      string `json:"to_iban"`
	PayeeName   string `json:"payee_name"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}

// CreatePayment handles POST /payments. 202 Accepted with the payment
// (status `received`) on success, 400 for invalid input, 404 when
// the payer or payee account does not exist. The balance is not moved
// here — settlement is the worker's job (issues #15–#18).
func (h *PaymentHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	var req createPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	payment, err := h.service.CreatePayment(req.FromIBAN, req.ToIBAN, req.PayeeName, req.AmountCents, req.Currency)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusAccepted, payment)
}

// GetPayment handles GET /payments/{id}. 200 with the payment (its
// current status in the received → processing → settled/failed
// lifecycle), 404 when the id does not exist.
func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	payment, err := h.service.GetPayment(r.PathValue("id"))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPaymentNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, payment)
}
