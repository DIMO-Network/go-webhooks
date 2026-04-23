// A minimal webhook receiver that handles the verification handshake and
// prints every event it receives.
//
//	VERIFICATION_TOKEN=my-token go run ./examples/receiver
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/DIMO-Network/go-webhooks/receiver"
)

func main() {
	token := os.Getenv("VERIFICATION_TOKEN")
	if token == "" {
		log.Fatal("VERIFICATION_TOKEN is required")
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	h := &receiver.Handler{
		VerificationToken: token,
		OnEvent: func(w http.ResponseWriter, r *http.Request, e *receiver.Event) error {
			fmt.Printf("event %s type=%s subject=%s asset=%s\n", e.ID, e.Type, e.Subject, e.AssetDID)
			if sig, err := e.AsSignal(); err == nil {
				fmt.Printf("  signal %s = %v (%s)\n", sig.Name, sig.ValueNumber, sig.Timestamp)
			}
			return nil
		},
	}

	http.Handle("/webhook", h)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
