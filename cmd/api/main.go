// Command api is the HTTP entrypoint of the SEPA Instant payments backend.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/AmrmDev/go-sepa-payments/internal/application"
	"github.com/AmrmDev/go-sepa-payments/internal/infrastructure/memory"
	transporthttp "github.com/AmrmDev/go-sepa-payments/internal/transport/http"
)

// testSeedAccounts are created on every startup, in the in-memory
// store only — nothing is persisted, and they vanish when the process
// stops. They exist so payments can be tested immediately, without
// creating accounts first (issue #9).
//
//   - Payer: DE89 3704 0044 0532 0130 00, €10,000,000.00
//     (1,000,000,000 cents) — deliberately high: at the €100,000
//     product limit it covers 100 maximum-size payments.
//   - Payee: FR14 2004 1010 0505 0001 3M02 606, €0.00 — the
//     destination for test payments.
var testSeedAccounts = []struct {
	iban    string
	balance int64
}{
	{"DE89 3704 0044 0532 0130 00", 1_000_000_000},
	{"FR14 2004 1010 0505 0001 3M02 606", 0},
}

// seedTestAccounts creates the test accounts through the use case and
// returns the first error, so main can fail fast on a bad seed.
func seedTestAccounts(service *application.AccountService) error {
	for _, seed := range testSeedAccounts {
		account, err := service.CreateAccount(seed.iban, seed.balance)
		if err != nil {
			return fmt.Errorf("seeding test account %s: %w", seed.iban, err)
		}
		log.Printf("test account seeded: %s balance_cents=%d", account.IBAN, account.BalanceCents)
	}
	return nil
}

// buildMux wires the HTTP routes. Kept separate from main so the
// wiring itself is testable without starting a server.
func buildMux(accountService *application.AccountService, paymentService *application.PaymentService, statementService *application.StatementService) *http.ServeMux {
	accountHandler := transporthttp.NewAccountHandler(accountService)
	paymentHandler := transporthttp.NewPaymentHandler(paymentService)
	statementHandler := transporthttp.NewStatementHandler(statementService)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": "go-sepa-payments",
		})
	})
	mux.HandleFunc("POST /accounts", accountHandler.CreateAccount)
	mux.HandleFunc("GET /accounts/{iban}", accountHandler.GetAccount)
	mux.HandleFunc("GET /accounts/{iban}/statement", statementHandler.GetStatement)
	mux.HandleFunc("POST /payments", paymentHandler.CreatePayment)
	mux.HandleFunc("GET /payments/{id}", paymentHandler.GetPayment)
	return mux
}

// run wires the server and starts listening. It returns the listen
// error (or a seed error) instead of exiting, so main stays a
// two-line entrypoint and run itself is testable — including its
// error paths — without starting a real server in tests.
func run(addr string) error {
	accountStore := memory.NewAccountStore()
	accountService := application.NewAccountService(accountStore)
	paymentService := application.NewPaymentService(memory.NewPaymentStore(), accountStore)
	statementService := application.NewStatementService(accountStore, memory.NewLedgerStore())

	if err := seedTestAccounts(accountService); err != nil {
		return err
	}

	log.Printf("go-sepa-payments listening on %s", addr)
	// ReadHeaderTimeout is required by gosec (G112, Slowloris):
	// without it a client can hold a connection open forever by
	// sending headers slowly. 5s is generous for this API.
	server := &http.Server{
		Addr:              addr,
		Handler:           buildMux(accountService, paymentService, statementService),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server.ListenAndServe()
}

func main() {
	if err := run(":8080"); err != nil {
		log.Fatal(err)
	}
}
