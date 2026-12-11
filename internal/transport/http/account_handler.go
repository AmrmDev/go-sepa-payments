// Package http holds the HTTP transport: it translates JSON requests
// into application use cases and use-case results into HTTP responses.
// It owns no business rule.
package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/AmrmDev/go-sepa-payments/internal/application"
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// AccountHandler serves POST /accounts and GET /accounts/{iban}.
type AccountHandler struct {
	service *application.AccountService
}

// NewAccountHandler creates the handler with its use case.
func NewAccountHandler(service *application.AccountService) *AccountHandler {
	return &AccountHandler{service: service}
}

type createAccountRequest struct {
	IBAN                string `json:"iban"`
	InitialBalanceCents int64  `json:"initial_balance_cents"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// CreateAccount handles POST /accounts. 201 with the account on
// success, 400 for an invalid IBAN or balance, 409 for a duplicate.
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	account, err := h.service.CreateAccount(req.IBAN, req.InitialBalanceCents)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountExists):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusCreated, account)
}

// GetAccount handles GET /accounts/{iban}. 200 with the account,
// 400 for an invalid IBAN, 404 when the account does not exist.
func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	account, err := h.service.GetAccount(r.PathValue("iban"))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, account)
}
