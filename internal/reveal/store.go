// Package reveal keeps the plaintext behind a mask for at most one hour in
// RAM and serves it to the admin on explicit request (ADR-0018). Nothing
// here is ever persisted, logged or sent over SSE.
package reveal

import (
	"strings"
	"sync"
	"time"

	"github.com/niclasedge/tollgate/internal/pipeline"
	"github.com/niclasedge/tollgate/internal/redact"
)

const (
	// DefaultTTL is how long a value stays retrievable.
	DefaultTTL = time.Hour
	// DefaultMaxEntries caps the number of entries; the oldest goes first.
	DefaultMaxEntries = 10000
	// MaxValueBytes: larger values are not kept.
	MaxValueBytes = 16 << 10
	// DefaultMaxBytes caps the sum of all values; the oldest goes first.
	DefaultMaxBytes = 16 << 20
)

// excluded reports the placeholder types that are never kept: the word and
// name lists are themselves confidential (ADR-0009, ADR-0021), private keys
// are too valuable.
func excluded(typ string) bool { return redact.IsListType(typ) || typ == "private_key" }

// isPrivateKey catches PEM and PGP private keys that a custom rule matched under a
// type of its own.
func isPrivateKey(v string) bool { return strings.Contains(v, "PRIVATE KEY") }

// Options configures a Store. Zero values select the defaults.
type Options struct {
	TTL        time.Duration
	MaxEntries int
	// Now is the clock (tests); default time.Now.
	Now func() time.Time
}

type key struct{ trace, placeholder string }

type entry struct {
	typ, value string
	expires    time.Time
}

// Store is the RAM-only mapping (trace ID, placeholder) -> (type, value).
// It is safe for concurrent use.
type Store struct {
	ttl time.Duration
	max int
	now func() time.Time

	mu      sync.Mutex
	entries map[key]entry
	order   []key       // insertion order; expiry times are nondecreasing along it
	bytes   int         // sum of the value lengths
	timer   *time.Timer // runs while entries exist, so they expire without traffic
}

// New returns an empty Store.
func New(o Options) *Store {
	s := &Store{ttl: o.TTL, max: o.MaxEntries, now: o.Now, entries: map[key]entry{}}
	if s.ttl <= 0 {
		s.ttl = DefaultTTL
	}
	if s.max <= 0 {
		s.max = DefaultMaxEntries
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// Remember keeps the values of the given redact-stage matches of one trace.
// Matches without placeholder or value, of an excluded type, private keys and
// values over MaxValueBytes are skipped; a key already kept stays unchanged.
// The arguments are only read.
func (s *Store) Remember(traceID string, matches []pipeline.Match, values map[string]string) {
	if traceID == "" || len(matches) == 0 || len(values) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.expire(now)
	for _, m := range matches {
		v, ok := values[m.Placeholder]
		if !ok || m.Placeholder == "" || excluded(m.Type) || len(v) > MaxValueBytes || isPrivateKey(v) {
			continue
		}
		k := key{traceID, m.Placeholder}
		if _, ok := s.entries[k]; ok {
			continue
		}
		for len(s.order) >= s.max || (s.bytes+len(v) > DefaultMaxBytes && len(s.order) > 0) {
			s.drop()
		}
		// The value is a substring of the whole decoded text block; without a
		// copy the entry would keep that text in RAM.
		s.entries[k] = entry{typ: m.Type, value: strings.Clone(v), expires: now.Add(s.ttl)}
		s.order = append(s.order, k)
		s.bytes += len(v)
	}
	s.arm(now)
}

// Lookup returns type and value of a placeholder of a trace, if it is still
// kept.
func (s *Store) Lookup(traceID, placeholder string) (typ, value string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire(s.now())
	e, ok := s.entries[key{traceID, placeholder}]
	return e.typ, e.value, ok
}

// Len is the number of live entries.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire(s.now())
	return len(s.order)
}

// expire removes expired entries from the front of the insertion order.
func (s *Store) expire(now time.Time) {
	for len(s.order) > 0 && !now.Before(s.entries[s.order[0]].expires) {
		s.drop()
	}
}

// arm starts the timer for the oldest entry unless it already runs. The caller
// holds the lock.
func (s *Store) arm(now time.Time) {
	if s.timer != nil || len(s.order) == 0 {
		return
	}
	s.timer = time.AfterFunc(s.entries[s.order[0]].expires.Sub(now), func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.timer = nil
		now := s.now()
		s.expire(now)
		s.arm(now)
	})
}

// drop removes the oldest entry.
func (s *Store) drop() {
	s.bytes -= len(s.entries[s.order[0]].value)
	delete(s.entries, s.order[0])
	s.order[0] = key{}
	s.order = s.order[1:]
	if len(s.order) == 0 {
		s.order = nil // let the backing array go
	}
}
