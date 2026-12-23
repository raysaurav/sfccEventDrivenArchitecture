package main
import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestReceiver(t *testing.T) {
 t.Setenv("WEBHOOK_TOKEN", "test-secret")
 cases := []struct{name, token, body string; status int}{
  {"valid", "test-secret", `{"eventType":"sf.cc.replication.completed","payload":{"success":true}}`, 200},
  {"unauthorized", "wrong", `{"eventType":"test"}`, 401},
  {"bad-json", "test-secret", `{bad`, 400},
 }
 for _, tc := range cases { t.Run(tc.name, func(t *testing.T) {
  r := httptest.NewRequest(http.MethodPost, "/api/events", strings.NewReader(tc.body))
  r.Header.Set("Content-Type", "application/json")
  r.Header.Set("Authorization", "Bearer "+tc.token)
  w := httptest.NewRecorder(); handler().ServeHTTP(w,r)
  if w.Code != tc.status {t.Fatalf("got %d, want %d: %s",w.Code,tc.status,w.Body.String())}
 }) }
}
