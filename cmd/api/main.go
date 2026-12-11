// Command api is the HTTP entrypoint of the SEPA Instant payments backend.
package main

import (
	"encoding/json"
	"log"
	"net/http"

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

func main() {
	store := memory.NewAccountStore()
	accountService := application.NewAccountService(store)

	for _, seed := range testSeedAccounts {
		account, err := accountService.CreateAccount(seed.iban, seed.balance)
		if err != nil {
			log.Fatalf("seeding test account %s: %v", seed.iban, err)
		}
		log.Printf("test account seeded: %s balance_cents=%d", account.IBAN, account.BalanceCents)
	}

	accountHandler := transporthttp.NewAccountHandler(accountService)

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

	log.Println("go-sepa-payments listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
