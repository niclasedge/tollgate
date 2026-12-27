package reveal

import (
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"

	"github.com/niclasedge/tollgate/internal/pipeline"
)

// The redact stage hands over substrings of the whole decoded text block. An
// entry must hold its own copy, or it would keep the surrounding text
// (private keys, word-list entries) in RAM.
func TestStoreKeepsOnlyTheValueNotTheSurroundingText(t *testing.T) {
	text := strings.Repeat("x", 1<<16) + fakeMail + strings.Repeat("y", 1<<16)
	v := text[1<<16 : 1<<16+len(fakeMail)]
	s := New(Options{Now: newClock().now})
	s.Remember("t1", []pipeline.Match{m("email", ph("email", 1))}, map[string]string{ph("email", 1): v})
	_, got, ok := s.Lookup("t1", ph("email", 1))
	if !ok || got != fakeMail {
		t.Fatalf("Lookup = %q %v", got, ok)
	}
	if unsafe.StringData(got) == unsafe.StringData(v) {
		t.Fatal("entry points into the surrounding text")
	}
}

func TestStoreCapsTotalBytes(t *testing.T) {
	s := New(Options{Now: newClock().now})
	big := strings.Repeat("A", MaxValueBytes) // exactly the limit is kept
	fit := DefaultMaxBytes / MaxValueBytes
	for i := 1; i <= fit+1; i++ {
		s.Remember("t"+strconv.Itoa(i), []pipeline.Match{m("api_key", ph("api_key", 1))}, map[string]string{ph("api_key", 1): big})
	}
	if s.Len() != fit {
		t.Fatalf("Len = %d, want %d", s.Len(), fit)
	}
	if _, _, ok := s.Lookup("t1", ph("api_key", 1)); ok {
		t.Error("oldest entry not evicted by the byte cap")
	}
	if _, _, ok := s.Lookup("t"+strconv.Itoa(fit+1), ph("api_key", 1)); !ok {
		t.Error("newest entry missing")
	}
}

// Without any further traffic the values must leave RAM after the TTL. The
// test reads the fields directly: Len and Lookup expire entries themselves.
func TestStoreExpiresWithoutTraffic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(Options{})
		held := func() (int, int) {
			s.mu.Lock()
			defer s.mu.Unlock()
			return len(s.entries), len(s.order)
		}
		add := func(id string) {
			s.Remember(id, []pipeline.Match{m("email", ph("email", 1))}, map[string]string{ph("email", 1): fakeMail})
		}
		add("t1")
		time.Sleep(30 * time.Minute)
		add("t2")
		time.Sleep(30 * time.Minute)
		synctest.Wait()
		if e, o := held(); e != 1 || o != 1 {
			t.Fatalf("after 1 h: %d entries, %d keys held, want only t2", e, o)
		}
		time.Sleep(30 * time.Minute)
		synctest.Wait()
		if e, o := held(); e != 0 || o != 0 {
			t.Fatalf("after the TTL of t2: %d entries, %d keys still held", e, o)
		}
		add("t3") // the timer starts again after the store ran empty
		time.Sleep(DefaultTTL)
		synctest.Wait()
		if e, _ := held(); e != 0 {
			t.Fatalf("second round: %d entries still held", e)
		}
	})
}

// A custom rule can match a PEM block under its own type; the key itself must
// still never be kept.
func TestStoreSkipsPrivateKeysOfAnyType(t *testing.T) {
	s := New(Options{Now: newClock().now})
	s.Remember("t1", []pipeline.Match{m("ssh_key", ph("ssh_key", 1)), m("pgp_key", ph("pgp_key", 1))}, map[string]string{
		ph("ssh_key", 1): "-----BEGIN FAKE PRIVATE KEY-----",
		ph("pgp_key", 1): "-----BEGIN PGP PRIVATE KEY BLOCK-----",
	})
	if s.Len() != 0 {
		t.Fatalf("%d private keys kept under a custom type", s.Len())
	}
}

func TestStoreConcurrentUse(t *testing.T) {
	s := New(Options{MaxEntries: 50})
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 200 {
				id := strconv.Itoa(g) + "-" + strconv.Itoa(i)
				s.Remember(id, []pipeline.Match{m("email", ph("email", 1))}, map[string]string{ph("email", 1): fakeMail})
				s.Lookup(id, ph("email", 1))
			}
		})
	}
	wg.Wait()
	if s.Len() != 50 {
		t.Fatalf("Len = %d, want 50", s.Len())
	}
}
