package server

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/niclasedge/tollgate/internal/redact"
	"github.com/niclasedge/tollgate/internal/reveal"
)

// TestProxyRemembersRedactValuesForReveal: the proxy hands the redact-stage
// matches of a trace to the reveal store (ADR-0018), and the upstream body is
// byte-identical to a proxy without reveal store.
func TestProxyRemembersRedactValuesForReveal(t *testing.T) {
	mail := strings.Join([]string{"jane.roe", "example.invalid"}, "@")
	key := strings.Join([]string{"sk-ant-api03-", "fakefakefakefakefakefake0000"}, "")
	pem := "-----BEGIN PRIVATE KEY-----\nZmFrZQ==\n-----END PRIVATE KEY-----"
	body := `{"model":"claude-test","stream":false,"messages":[{"role":"user","content":` +
		jsonQuote(t, "mail "+mail+" key "+key+" "+pem+" again "+mail) + `}]}`

	run := func(rv Revealer) ([]byte, string) {
		st := openStore(t)
		up := newUpstream(t, okJSON)
		ts := newProxy(t, up, proxyOpts{store: st, reveal: rv}, redact.NewStage(redact.Builtin()))
		if resp, b := doReq(t, http.MethodPost, ts.URL+"/v1/messages", body, auth(nil)); resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		tr := waitFinished(t, st)
		return up.seen()[0].Body, tr.ID
	}

	rv := reveal.New(reveal.Options{Now: time.Now})
	withReveal, traceID := run(rv)
	without, _ := run(nil)
	if !bytes.Equal(withReveal, without) {
		t.Fatalf("upstream body differs with reveal store:\n%s\n%s", withReveal, without)
	}
	for ph, want := range map[string]string{"<redacted:email_1>": mail, "<redacted:api_key_1>": key} {
		typ, v, ok := rv.Lookup(traceID, ph)
		if !ok || v != want || typ == "" {
			t.Errorf("Lookup(%s) = %q %q %v", ph, typ, v, ok)
		}
	}
	if _, _, ok := rv.Lookup(traceID, "<redacted:private_key_1>"); ok {
		t.Error("private key kept for reveal")
	}
	if rv.Len() != 2 {
		t.Errorf("Len = %d, want 2", rv.Len())
	}
}

func jsonQuote(t *testing.T, s string) string {
	t.Helper()
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
