// Command catalogue is the Ruqqi Academy catalogue service (Phase 0 skeleton).
// It serves liveness/readiness only; business logic arrives in a later
// phase. It intentionally does NOT connect to any database yet —
// /ready answers 503 until one exists.
package main

import (
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/config"
	"github.com/hopealbert/ruqqiacademy/shared/logging"
)

func main() {
	log := logging.New("catalogue")
	port := config.Get("PORT", "8082")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ok", "service": "catalogue"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		// TODO: return 200 once a database connection exists (Phase 1+).
		apierr.WriteError(w, apierr.CodeNotImplemented, "service not ready: database not connected", http.StatusServiceUnavailable, nil)
	})

	log.Info("listening", "addr", ":"+port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Error("service exited", "error", err)
	}
}
