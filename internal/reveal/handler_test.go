package reveal

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/niclasedge/tollgate/internal/auth"
	"github.com/niclasedge/tollgate/internal/pipeline"
)

const adminToken = "test-admin-token-not-secret"

func newHandler(t *testing.T, c *clock) (*Store, http.Handler, *bytes.Buffer) {
	t.Helper()
	s := New(Options{Now: c.now})
	s.Remember("t1", []pipeline.Match{m("email", ph("email", 1)), m("word", ph("word", 1))},
		map[string]string{ph("email", 1): fakeMail, ph("word", 1): "Projekt Falke"})
	logs := &bytes.Buffer{}
	mux := http.NewServeMux()
	Register(mux, s, slog.New(slog.NewJSONHandler(logs, nil)))
	return s, auth.RequireAdmin(adminToken, mux), logs
}

func post(h http.Handler, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/api/reveal", strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestRevealEndpoint(t *testing.T) {
	c := newClock()
	_, h, logs := newHandler(t, c)
	body := `{"trace_id":"t1","placeholder":"` + ph("email", 1) + `"}`

	for _, tok := range []string{"", "wrong"} {
		w := post(h, tok, body)
		if w.Code != http.StatusUnauthorized || strings.Contains(w.Body.String(), fakeMail) {
			t.Errorf("token %q: %d %s", tok, w.Code, w.Body)
		}
	}

	w := post(h, adminToken, body)
	if w.Code != 200 {
		t.Fatalf("reveal = %d %s", w.Code, w.Body)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}
	var got RevealResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Value != fakeMail {
		t.Fatalf("body = %s (%v)", w.Body, err)
	}

	for name, b := range map[string]string{
		"unknown trace":       `{"trace_id":"t9","placeholder":"` + ph("email", 1) + `"}`,
		"unknown placeholder": `{"trace_id":"t1","placeholder":"` + ph("email", 2) + `"}`,
		"word list":           `{"trace_id":"t1","placeholder":"` + ph("word", 1) + `"}`,
	} {
		w := post(h, adminToken, b)
		if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "nicht mehr verfügbar") || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	c.add(DefaultTTL)
	if w := post(h, adminToken, body); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "nicht mehr verfügbar") {
		t.Errorf("expired: %d %s", w.Code, w.Body)
	}

	for name, b := range map[string]string{
		"no json":       `nope`,
		"bad grammar":   `{"trace_id":"t1","placeholder":"<redacted:Email_1>"}`,
		"empty trace":   `{"trace_id":"","placeholder":"` + ph("email", 1) + `"}`,
		"long trace":    `{"trace_id":"` + strings.Repeat("x", 65) + `","placeholder":"` + ph("email", 1) + `"}`,
		"unknown field": `{"trace_id":"t1","placeholder":"` + ph("email", 1) + `","x":1}`,
		"too large":     `{"trace_id":"t1","placeholder":"` + ph("email", 1) + `","pad":"` + strings.Repeat("x", 2048) + `"}`,
	} {
		if w := post(h, adminToken, b); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}

	// The access log names type and placeholder, never the value.
	out := logs.String()
	if strings.Contains(out, fakeMail) || strings.Contains(out, "Projekt Falke") {
		t.Fatalf("log contains a value: %s", out)
	}
	var seen bool
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var l map[string]any
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		for k := range l {
			switch k {
			case "time", "level", "msg", "type", "placeholder":
			default:
				t.Errorf("log line carries field %q: %s", k, line)
			}
		}
		if l["msg"] == "reveal" && l["type"] == "email" && l["placeholder"] == ph("email", 1) {
			seen = true
		}
	}
	if !seen {
		t.Errorf("no access log line with type and placeholder: %s", out)
	}
}
