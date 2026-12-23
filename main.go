package main

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type Event struct {
	EventType string          `json:"eventType"`
	Timestamp string          `json:"timestamp"`
	TenantID  string          `json:"tenantId"`
	Payload   json.RawMessage `json:"payload"`
}

func sfccHeaders(h http.Header) map[string][]string {
	out := map[string][]string{}
	for name, values := range h {
		if strings.HasPrefix(strings.ToLower(name), "x-sf-cc-") {
			out[strings.ToLower(name)] = append([]string(nil), values...)
		}
	}
	return out
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("POST /api/events", func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("WEBHOOK_TOKEN")
		if secret == "" {
			http.Error(w, "not configured", 503)
			return
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(auth, "Bearer ")), []byte(secret)) != 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
			http.Error(w, "JSON required", 415)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 256*1024)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "invalid body or too large", 413)
			return
		}
		if !json.Valid(body) {
			http.Error(w, "invalid JSON", 400)
			return
		}
		var e Event
		if err := json.Unmarshal(body, &e); err != nil {
			http.Error(w, "invalid event", 400)
			return
		}
		eventID := r.Header.Get("x-sf-cc-event-id")
		if e.EventType == "" && eventID == "" {
			http.Error(w, "missing event type", 400)
			return
		}
		// POC: the payload may contain PII. Redact before using with real shopper/order events.
		headersJSON, _ := json.Marshal(sfccHeaders(r.Header))
		log.Printf("sfcc_event received_at=%s event_type=%q tenant=%q headers=%s body=%s", time.Now().UTC().Format(time.RFC3339), e.EventType, e.TenantID, headersJSON, body)
		if e.EventType == "" {
			e.EventType = eventID
		}
		respond(w, 200, map[string]string{"status": "received", "eventType": e.EventType})
	})
	return mux
}
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Fatal(http.ListenAndServe(":"+port, handler()))
}
