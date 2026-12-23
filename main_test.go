package main
import("net/http";"net/http/httptest";"strings";"testing")
func TestWebhook(t *testing.T){
 t.Setenv("WEBHOOK_TOKEN","test-secret")
 for _,tc:=range []struct{name,token,body string;status int}{
 {"valid","test-secret",`{"eventType":"sf.cc.order.placed","payload":{}}`,200},
 {"unauthorized","wrong",`{"eventType":"test"}`,401},
 {"invalid","test-secret",`{bad`,400},
 }{t.Run(tc.name,func(t *testing.T){r:=httptest.NewRequest("POST","/api/events",strings.NewReader(tc.body));r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+tc.token);w:=httptest.NewRecorder();handler().ServeHTTP(w,r);if w.Code!=tc.status {t.Fatalf("got %d expected %d",w.Code,tc.status)}})}
}
func TestSFCCHeaders(t *testing.T){h:=http.Header{};h.Set("X-SF-CC-Event-ID","sf.cc.order.placed");h.Set("X-SF-CC-Example","value");h.Set("Authorization","secret");h.Set("Cookie","private");got:=sfccHeaders(h);if len(got)!=2 || got["x-sf-cc-event-id"][0]!="sf.cc.order.placed" {t.Fatalf("unexpected headers %v",got)}}
