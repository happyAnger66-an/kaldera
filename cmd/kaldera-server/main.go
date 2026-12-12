// Command kaldera-server serves the Kaldera REST API and UI.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"

	"github.com/r-infra/kaldera/internal/planner"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /api/v1/estimate", handleEstimate)

	log.Printf("kaldera-server listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func handleEstimate(w http.ResponseWriter, r *http.Request) {
	var req planner.EstimateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	est, err := planner.EstimateMemory(req)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, est)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
