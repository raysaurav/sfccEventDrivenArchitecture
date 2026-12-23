package main

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxBody = 256 * 1024

type Event struct {
	EventType string          `json:"eventType"`
	Timestamp string          `json:"timestamp"`
	TenantID  string          `json:"tenantId"`
	Payload   json.RawMessage `json:"payload"`
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "sfcc-event-receiver"})
	})
	mux.HandleFunc("POST /api/events", func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("WEBHOOK_TOKEN")
		if secret == "" {
			http.Error(w, "receiver not configured", http.StatusServiceUnavailable)
			return
		}
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(token), []byte(secret)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(ct), "application/json") {
			http.Error(w, "content type must be application/json", http.StatusUnsupportedMediaType)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "body too large or unreadable", http.StatusRequestEntityTooLarge)
			return
		}
		if !json.Valid(body) {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		var event Event
		if err := json.Unmarshal(body, &event); err != nil {
			http.Error(w, "invalid event", http.StatusBadRequest)
			return
		}
		eventID := r.Header.Get("x-sf-cc-event-id")
		if event.EventType == "" && eventID == "" {
			http.Error(w, "missing event type", http.StatusBadRequest)
			return
		}
		// POC: log raw JSON. Do not log secrets, authorization headers, or PII in production.
		log.Printf("sfcc_event received_at=%s event_header=%q event_type=%q tenant=%q body=%s", time.Now().UTC().Format(time.RFC3339), eventID, event.EventType, event.TenantID, string(body))
		writeJSON(w, http.StatusOK, map[string]string{"status": "received", "eventType": firstNonEmpty(event.EventType, eventID)})
	})
	return mux
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), handler()))
}
