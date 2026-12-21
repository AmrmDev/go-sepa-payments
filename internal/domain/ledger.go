package domain

import "time"

// Ledger entry types. One settled payment writes two entries: a debit
// on the payer and a credit on the payee, both with the same
// payment_id (docs/data-model.md §5).
const (
	LedgerEntryDebit  = "debit"
	LedgerEntryCredit = "credit"
)

// LedgerEntry is one append-only line of an account statement. It
// mirrors the sepa-ledger-entries table in docs/data-model.md §5:
// AmountCents is signed (negative on debit, positive on credit) and
// BalanceAfterCents is the account balance immediately after this
// entry, so the statement is a query, never a recomputed balance.
//
// Entries are written by settlement (issues #16 and #19). Issue #11
// builds the read side: GET /accounts/{iban}/statement. Until the
// worker settles payments, statements are legitimately empty — a
// payment in status `received` has not moved money and must not show
// up as a debit.
type LedgerEntry struct {
	IBAN              string    `json:"iban"`
	PaymentID         string    `json:"payment_id"`
	AmountCents       int64     `json:"amount_cents"`
	BalanceAfterCents int64     `json:"balance_after_cents"`
	CounterpartyIBAN  string    `json:"counterparty_iban"`
	Type              string    `json:"type"`
	CreatedAt         time.Time `json:"created_at"`
}

// LedgerRepository is the port the application uses for statement
// entries. Append is the settlement write (issues #16/#19);
// ListByIBAN is the statement read (issue #11), newest first, mapping
// to a DynamoDB Query on iban when persistence lands
// (docs/data-model.md §6). Entries are never updated or deleted.
type LedgerRepository interface {
	Append(entry *LedgerEntry) error
	ListByIBAN(iban string) ([]*LedgerEntry, error)
}
