// Package status reports the subscription state for client scripts (#140):
// active and inactive accounts with their 5-hour and 7-day windows and
// whether a new login is needed. It never returns token files.
package status

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/niclasedge/tollgate/internal/accounts"
)

// Source is the part of accounts.Manager the report reads.
type Source interface {
	List(ctx context.Context) ([]accounts.Account, error)
	Usage(ctx context.Context, id string) (accounts.UsageSnapshot, error)
}

// Window is one usage window as seen at request time.
type Window struct {
	Utilization *float64 `json:"utilization"`             // percent, null if unknown
	ResetsAt    string   `json:"resets_at,omitempty"`     // RFC 3339
	ResetsInMin *int     `json:"resets_in_min,omitempty"` // whole minutes, never negative
	ObservedAt  string   `json:"observed_at,omitempty"`   // RFC 3339, time of this value
}

// Account is one subscription in the report.
type Account struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Status          string `json:"status"`
	Auth            string `json:"auth"` // valid, expired, relogin or unknown
	ReloginRequired bool   `json:"relogin_required"`
	FiveHour        Window `json:"five_hour"`
	SevenDay        Window `json:"seven_day"`
	ObservedAt      string `json:"observed_at,omitempty"`
	Error           string `json:"error,omitempty"`
}

// Report is the body of GET /status.
type Report struct {
	Active   *Account  `json:"active"`
	Inactive []Account `json:"inactive"`
}

// Build reads all accounts and their usage. A usage error stays on its
// account; only a failed account list fails the report.
func Build(ctx context.Context, src Source, now time.Time) (Report, error) {
	list, err := src.List(ctx)
	if err != nil {
		return Report{}, err
	}
	r := Report{Inactive: []Account{}}
	for _, a := range list {
		out := Account{Name: a.Name, Email: a.Email, Status: a.Status, Auth: accounts.TokenUnknown}
		u, err := src.Usage(ctx, a.ID)
		if err != nil {
			out.Error = "Limits momentan nicht abrufbar"
		} else {
			out.FiveHour, out.SevenDay = window(u.FiveHour, u.ObservedAt, now), window(u.SevenDay, u.ObservedAt, now)
			out.ObservedAt, out.Error = u.ObservedAt, u.Error
			if u.License != nil && u.License.Token != "" {
				out.Auth = u.License.Token
			}
		}
		out.ReloginRequired = out.Auth == accounts.TokenRelogin
		if a.Active && r.Active == nil {
			r.Active = &out
		} else {
			r.Inactive = append(r.Inactive, out)
		}
	}
	return r, nil
}

// window converts one usage window. Each window keeps its own measurement time,
// because a new 5-hour value must not make an old weekly value look current;
// snapshotAt is used when the window has none.
func window(w accounts.UsageWindow, snapshotAt string, now time.Time) Window {
	out := Window{Utilization: w.Utilization}
	if w.Utilization != nil {
		out.ObservedAt = w.ObservedAt
		if out.ObservedAt == "" {
			out.ObservedAt = snapshotAt
		}
	}
	if t, err := time.Parse(time.RFC3339, w.Reset); err == nil {
		out.ResetsAt = w.Reset
		m := max(0, int(math.Floor(t.Sub(now).Minutes())))
		out.ResetsInMin = &m
	}
	return out
}

// Text renders one line per account, the active one first and marked "*".
func (r Report) Text() string {
	var b strings.Builder
	if r.Active != nil {
		line(&b, "*", *r.Active)
	}
	for _, a := range r.Inactive {
		line(&b, " ", a)
	}
	return b.String()
}

func line(b *strings.Builder, mark string, a Account) {
	fmt.Fprintf(b, "%s %s <%s> 5h %s 7d %s auth %s", mark, a.Name, a.Email, windowText(a.FiveHour), windowText(a.SevenDay), a.Auth)
	if a.ReloginRequired {
		b.WriteString(" RELOGIN")
	}
	if a.Error != "" {
		fmt.Fprintf(b, " (%s)", a.Error)
	}
	b.WriteByte('\n')
}

func windowText(w Window) string {
	if w.Utilization == nil {
		return "-"
	}
	s := fmt.Sprintf("%.0f%%", *w.Utilization)
	if w.ResetsInMin != nil {
		m := *w.ResetsInMin
		if m >= 24*60 {
			s += fmt.Sprintf(" reset %dd%dh", m/(24*60), m%(24*60)/60)
		} else {
			s += fmt.Sprintf(" reset %dh%02dm", m/60, m%60)
		}
	}
	return s
}

// Handler serves the report as JSON, or as text with ?format=text. The caller
// checks the client key.
func Handler(src Source, now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rep, err := Build(r.Context(), src, now())
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"accounts not readable"}}`))
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Query().Get("format") == "text" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write([]byte(rep.Text()))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rep)
	})
}
