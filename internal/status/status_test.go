package status

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/niclasedge/tollgate/internal/accounts"
)

var now = time.Date(2026, 10, 10, 12, 0, 0, 0, time.UTC)

type fakeSource struct {
	list  []accounts.Account
	usage map[string]accounts.UsageSnapshot
}

func (f fakeSource) List(context.Context) ([]accounts.Account, error) { return f.list, nil }
func (f fakeSource) Usage(_ context.Context, id string) (accounts.UsageSnapshot, error) {
	u, ok := f.usage[id]
	if !ok {
		return u, errors.New("unknown")
	}
	return u, nil
}

func pct(v float64) *float64 { return &v }

func usageWindow(u float64, reset time.Time) accounts.UsageWindow {
	return accounts.UsageWindow{Utilization: pct(u), Reset: reset.Format(time.RFC3339)}
}

func source() fakeSource {
	return fakeSource{
		list: []accounts.Account{
			{ID: "b", Name: "Zweit", Email: "b@example.invalid", Status: "gespeichert"},
			{ID: "a", Name: "Haupt", Email: "a@example.invalid", Active: true, Status: "active"},
		},
		usage: map[string]accounts.UsageSnapshot{
			"a": {FiveHour: usageWindow(42.5, now.Add(90*time.Minute+30*time.Second)), SevenDay: usageWindow(12, now.Add(48*time.Hour)),
				ObservedAt: now.Format(time.RFC3339), License: &accounts.License{Token: accounts.TokenValid}},
			"b": {FiveHour: usageWindow(100, now.Add(-time.Minute)), SevenDay: accounts.UsageWindow{},
				Error: "Usage-Zugriff abgelaufen · Account neu anmelden", License: &accounts.License{Token: accounts.TokenRelogin}},
		},
	}
}

func TestBuildSplitsActiveAndInactive(t *testing.T) {
	r, err := Build(context.Background(), source(), now)
	if err != nil {
		t.Fatal(err)
	}
	if r.Active == nil || r.Active.Name != "Haupt" || len(r.Inactive) != 1 || r.Inactive[0].Name != "Zweit" {
		t.Fatalf("report = %+v", r)
	}
	a := r.Active
	if *a.FiveHour.Utilization != 42.5 || a.FiveHour.ResetsInMin == nil || *a.FiveHour.ResetsInMin != 90 {
		t.Errorf("five_hour = %+v", a.FiveHour)
	}
	if *a.SevenDay.ResetsInMin != 48*60 || a.Auth != accounts.TokenValid || a.ReloginRequired {
		t.Errorf("active = %+v", a)
	}
	b := r.Inactive[0]
	if !b.ReloginRequired || b.Auth != accounts.TokenRelogin || b.Error == "" {
		t.Errorf("inactive = %+v", b)
	}
	if *b.FiveHour.ResetsInMin != 0 {
		t.Errorf("past reset must clamp to 0, got %d", *b.FiveHour.ResetsInMin)
	}
	if b.SevenDay.Utilization != nil || b.SevenDay.ResetsInMin != nil {
		t.Errorf("unknown window must stay empty: %+v", b.SevenDay)
	}
}

func TestBuildWithoutActiveAndWithoutLicense(t *testing.T) {
	src := fakeSource{list: []accounts.Account{{ID: "x", Name: "X"}}, usage: map[string]accounts.UsageSnapshot{"x": {}}}
	r, err := Build(context.Background(), src, now)
	if err != nil {
		t.Fatal(err)
	}
	if r.Active != nil || len(r.Inactive) != 1 || r.Inactive[0].Auth != accounts.TokenUnknown {
		t.Fatalf("report = %+v", r)
	}
}

func TestBuildKeepsUsageErrorPerAccount(t *testing.T) {
	src := source()
	delete(src.usage, "b")
	r, err := Build(context.Background(), src, now)
	if err != nil {
		t.Fatal(err)
	}
	if r.Inactive[0].Error == "" {
		t.Error("usage error lost")
	}
}

// A fresh 5-hour value must not make an old weekly value look current: each
// window reports its own measurement time.
func TestBuildReportsObservedAtPerWindow(t *testing.T) {
	fresh, old := now.Format(time.RFC3339), now.Add(-72*time.Hour).Format(time.RFC3339)
	week := usageWindow(12, now.Add(48*time.Hour))
	week.ObservedAt = old
	src := fakeSource{
		list: []accounts.Account{{ID: "a", Name: "Haupt", Active: true}, {ID: "b", Name: "Zweit"}},
		usage: map[string]accounts.UsageSnapshot{
			"a": {FiveHour: usageWindow(42, now.Add(time.Hour)), SevenDay: week, ObservedAt: fresh},
			"b": {FiveHour: usageWindow(7, now.Add(time.Hour)), ObservedAt: fresh},
		},
	}
	r, err := Build(context.Background(), src, now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	type window struct {
		ObservedAt *string `json:"observed_at"`
	}
	type account struct {
		FiveHour window `json:"five_hour"`
		SevenDay window `json:"seven_day"`
	}
	var got struct {
		Active   account   `json:"active"`
		Inactive []account `json:"inactive"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if at := got.Active.SevenDay.ObservedAt; at == nil || *at != old {
		t.Errorf("seven_day must keep its own time %s: %s", old, b)
	}
	if at := got.Active.FiveHour.ObservedAt; at == nil || *at != fresh {
		t.Errorf("five_hour must fall back to the snapshot time %s: %s", fresh, b)
	}
	if at := got.Inactive[0].SevenDay.ObservedAt; at != nil {
		t.Errorf("a window without a value must not carry a time: %s", b)
	}
}

func TestText(t *testing.T) {
	r, _ := Build(context.Background(), source(), now)
	lines := strings.Split(strings.TrimSpace(r.Text()), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %q", lines)
	}
	if !strings.HasPrefix(lines[0], "* Haupt") || !strings.Contains(lines[0], "5h 42% reset 1h30m") || !strings.Contains(lines[0], "7d 12% reset 2d0h") {
		t.Errorf("active line = %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "  Zweit") || !strings.Contains(lines[1], "7d -") || !strings.Contains(lines[1], "RELOGIN") {
		t.Errorf("inactive line = %q", lines[1])
	}
}

func TestHandlerJSONAndText(t *testing.T) {
	h := Handler(source(), func() time.Time { return now })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("json: %d %s", rec.Code, rec.Header())
	}
	var r Report
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Active == nil {
		t.Fatalf("decode: %v %s", err, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "token\"") && strings.Contains(rec.Body.String(), "access") {
		t.Error("response leaks token data")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status?format=text", nil))
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") || !strings.HasPrefix(rec.Body.String(), "* Haupt") {
		t.Fatalf("text: %d %q", rec.Code, rec.Body)
	}
}
