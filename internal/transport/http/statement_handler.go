package http

import (
	"errors"
	"net/http"

	"github.com/AmrmDev/go-sepa-payments/internal/application"
	"github.com/AmrmDev/go-sepa-payments/internal/domain"
)

// StatementHandler serves GET /accounts/{iban}/statement.
type StatementHandler struct {
	service *application.StatementService
}

// NewStatementHandler creates the handler with its use case.
func NewStatementHandler(service *application.StatementService) *StatementHandler {
	return &StatementHandler{service: service}
}

type statementResponse struct {
	IBAN    string                `json:"iban"`
	Entries []*domain.LedgerEntry `json:"entries"`
}

// GetStatement handles GET /accounts/{iban}/statement. 200 with the
// account's ledger entries, newest first (empty until settlement
// writes entries, issues #16/#19), 400 for an invalid IBAN, 404 when
// the account does not exist.
func (h *StatementHandler) GetStatement(w http.ResponseWriter, r *http.Request) {
	iban := r.PathValue("iban")
	entries, err := h.service.GetStatement(iban)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, statementResponse{
		IBAN:    domain.NormalizeIBAN(iban),
		Entries: entries,
	})
}
