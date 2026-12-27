package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/niclasedge/tollgate/internal/pipeline"
)

func newStatusProxy(t *testing.T, up *mockUpstream, status http.Handler) string {
	t.Helper()
	srv, err := New(Options{
		Runner:      pipeline.NewRunner([]pipeline.Stage{&pipeline.Intake{Keys: fakeKeys{clientKey: "client-1"}}}),
		UpstreamURL: up.URL, UpstreamKey: cpaKey, Status: status,
	})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts.URL
}

func TestStatusNeedsClientKeyAndStaysLocal(t *testing.T) {
	up := newUpstream(t, okJSON)
	called := 0
	url := newStatusProxy(t, up, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called++
		_, _ = io.WriteString(w, `{"active":null,"inactive":[]}`)
	}))

	for _, hdr := range []map[string]string{nil, {"Authorization": "Bearer tg_wrong"}} {
		resp, b := doReq(t, http.MethodGet, url+"/status", "", hdr)
		var e struct{ Error struct{ Type string } }
		_ = json.Unmarshal(b, &e)
		if resp.StatusCode != 401 || e.Error.Type != "authentication_error" {
			t.Errorf("without key: %d %s", resp.StatusCode, b)
		}
	}
	if resp, _ := doReq(t, http.MethodHead, url+"/status", "", nil); resp.StatusCode != 401 {
		t.Errorf("HEAD without key: %d", resp.StatusCode)
	}
	if called != 0 {
		t.Fatal("status handler ran without a valid key")
	}
	resp, b := doReq(t, http.MethodGet, url+"/status", "", auth(nil))
	if resp.StatusCode != 200 || called != 1 {
		t.Fatalf("with key: %d %s", resp.StatusCode, b)
	}
	if len(up.seen()) != 0 {
		t.Fatal("/status reached the upstream")
	}
}

func TestStatusWithoutSourceIs503(t *testing.T) {
	up := newUpstream(t, okJSON)
	url := newStatusProxy(t, up, nil)
	resp, b := doReq(t, http.MethodGet, url+"/status", "", auth(nil))
	if resp.StatusCode != 503 {
		t.Fatalf("status %d: %s", resp.StatusCode, b)
	}
	if len(up.seen()) != 0 {
		t.Fatal("/status reached the upstream")
	}
}
