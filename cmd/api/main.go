// Command api is the HTTP entrypoint of the SEPA Instant payments backend.
// It currently exposes only a health check; payment endpoints arrive with
// the accounts & payments tasks.
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": "go-sepa-payments",
		})
	})

	log.Println("go-sepa-payments listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
