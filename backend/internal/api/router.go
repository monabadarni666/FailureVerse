package api

import (
	"encoding/json"
	"log"
	"net/http"
)

func NewRouter() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/health":
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
					"error": "method not allowed",
				})
				return
			}

			if r.URL.Path == "/health" {
				healthHandler(w, r)
				return
			}

			rootHandler(w, r)

		default:
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "route not found",
			})
		}
	})
}

func rootHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"name":    "FailureVerse",
		"message": "Distributed Systems Failure Simulation Platform",
	})
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "failureverse-api",
	})
}

func writeJSON(w http.ResponseWriter, status int, body map[string]string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
