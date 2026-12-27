package reveal

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/niclasedge/tollgate/internal/pipeline"
)

// clock is an injectable, manually advanced time source.
type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func newClock() *clock               { return &clock{t: time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)} }
func m(typ, ph string) pipeline.Match {
	return pipeline.Match{Type: typ, Rule: typ, Placeholder: ph, Mask: "•••"}
}
func ph(typ string, n int) string { return "<redacted:" + typ + "_" + strconv.Itoa(n) + ">" }

// Invented values only.
const (
	fakeMail = "jane.roe@example.invalid"
	fakeKey  = "sk-proj-FAKEFAKEFAKEFAKE0000"
)

func TestStoreRemembersAndExpiresAfterTTL(t *testing.T) {
	c := newClock()
	s := New(Options{Now: c.now})
	s.Remember("t1", []pipeline.Match{m("email", ph("email", 1)), m("api_key", ph("api_key", 1))},
		map[string]string{ph("email", 1): fakeMail, ph("api_key", 1): fakeKey})

	typ, v, ok := s.Lookup("t1", ph("email", 1))
	if !ok || typ != "email" || v != fakeMail {
		t.Fatalf("Lookup = %q %q %v", typ, v, ok)
	}
	if _, _, ok := s.Lookup("t2", ph("email", 1)); ok {
		t.Fatal("value of t1 visible under another trace ID")
	}
	c.add(DefaultTTL - time.Second)
	if _, _, ok := s.Lookup("t1", ph("api_key", 1)); !ok {
		t.Fatal("value gone before the TTL")
	}
	c.add(time.Second)
	if _, _, ok := s.Lookup("t1", ph("email", 1)); ok {
		t.Fatal("value still retrievable after 1 h")
	}
	if s.Len() != 0 {
		t.Fatalf("Len after TTL = %d, want 0 (expired entries removed)", s.Len())
	}
}

func TestStoreCapEvictsOldest(t *testing.T) {
	c := newClock()
	s := New(Options{Now: c.now, MaxEntries: 3})
	for i := 1; i <= 4; i++ {
		c.add(time.Second)
		s.Remember("t"+strconv.Itoa(i), []pipeline.Match{m("email", ph("email", 1))}, map[string]string{ph("email", 1): fakeMail})
	}
	if s.Len() != 3 {
		t.Fatalf("Len = %d, want 3", s.Len())
	}
	if _, _, ok := s.Lookup("t1", ph("email", 1)); ok {
		t.Error("oldest entry not evicted")
	}
	for _, id := range []string{"t2", "t3", "t4"} {
		if _, _, ok := s.Lookup(id, ph("email", 1)); !ok {
			t.Errorf("entry %s missing", id)
		}
	}
}

func TestStoreDefaults(t *testing.T) {
	c := newClock()
	s := New(Options{Now: c.now})
	ms := make([]pipeline.Match, 0, DefaultMaxEntries+5)
	vals := map[string]string{}
	for i := 1; i <= DefaultMaxEntries+5; i++ {
		p := ph("email", i)
		ms = append(ms, m("email", p))
		vals[p] = fakeMail
	}
	s.Remember("t1", ms, vals)
	if s.Len() != DefaultMaxEntries {
		t.Fatalf("Len = %d, want %d", s.Len(), DefaultMaxEntries)
	}
	if _, _, ok := s.Lookup("t1", ph("email", 5)); ok {
		t.Error("first entries not evicted")
	}
	if _, _, ok := s.Lookup("t1", ph("email", DefaultMaxEntries+5)); !ok {
		t.Error("newest entry missing")
	}
}

func TestStoreExclusions(t *testing.T) {
	s := New(Options{Now: newClock().now})
	big := strings.Repeat("A", MaxValueBytes+1)
	s.Remember("t1", []pipeline.Match{
		m("word", ph("word", 1)),
		m("private_key", ph("private_key", 1)),
		m("kunde", ph("kunde", 1)),
		m("vorname", ph("vorname", 1)),
		m("nachname", ph("nachname", 1)),
		m("customer_id", ph("customer_id", 1)),
		m("email", ph("email", 9)),     // no value in the mapping
		{Type: "email", Rule: "email"}, // no placeholder
	}, map[string]string{ph("word", 1): "Projekt Falke", ph("private_key", 1): "-----BEGIN FAKE PRIVATE KEY-----", ph("customer_id", 1): big,
		ph("kunde", 1): "Muster GmbH", ph("vorname", 1): "Zed", ph("nachname", 1): "Beispiel"})
	for _, p := range []string{ph("word", 1), ph("private_key", 1), ph("kunde", 1), ph("vorname", 1), ph("nachname", 1), ph("customer_id", 1), ph("email", 9)} {
		if _, _, ok := s.Lookup("t1", p); ok {
			t.Errorf("%s must not be kept", p)
		}
	}
	if s.Len() != 0 {
		t.Errorf("Len = %d, want 0", s.Len())
	}
}

func TestStoreFirstRememberWins(t *testing.T) {
	c := newClock()
	s := New(Options{Now: c.now})
	s.Remember("t1", []pipeline.Match{m("email", ph("email", 1)), m("email", ph("email", 1))}, map[string]string{ph("email", 1): fakeMail})
	if s.Len() != 1 {
		t.Fatalf("duplicate match stored twice: Len = %d", s.Len())
	}
	c.add(30 * time.Minute)
	s.Remember("t1", []pipeline.Match{m("email", ph("email", 1))}, map[string]string{ph("email", 1): "other@example.invalid"})
	_, v, _ := s.Lookup("t1", ph("email", 1))
	if v != fakeMail {
		t.Fatalf("value = %q, want the first one", v)
	}
	c.add(30 * time.Minute)
	if _, _, ok := s.Lookup("t1", ph("email", 1)); ok {
		t.Fatal("second Remember extended the TTL")
	}
}
