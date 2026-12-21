package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// pinned mimics the shape of the embedded CPA catalog, including fields the
// generator does not model.
const pinned = `{
  "claude": [
    {"id": "claude-opus-5-5", "native_capabilities": {"web_search": true}, "object": "model", "created": 1790035200,
     "owned_by": "anthropic", "type": "claude", "display_name": "Claude Opus 5.5", "description": "Latest premium model",
     "context_length": 1000000, "max_completion_tokens": 128000,
     "thinking": {"zero_allowed": false, "dynamic_allowed": true, "levels": ["low", "medium", "high", "xhigh", "max"]},
     "supportedInputModalities": ["text", "image"], "supportedOutputModalities": ["text"]},
    {"id": "claude-sonnet-5-5", "type": "claude", "display_name": "Claude Sonnet 5.5", "context_length": 1000000,
     "thinking": {"zero_allowed": true, "dynamic_allowed": true, "disable_type": "between_tools", "levels": ["low", "medium", "high", "xhigh", "max"]}}
  ],
  "gemini": [{"id": "gemini-x", "future_field": "a<b>&c"}],
  "meta": {"version": 7}
}`

func decode(t *testing.T, b []byte) map[string][]map[string]any {
	t.Helper()
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		t.Fatal(err)
	}
	out := map[string][]map[string]any{}
	for k, v := range top {
		var list []map[string]any
		if json.Unmarshal(v, &list) == nil {
			out[k] = list
		}
	}
	return out
}

func TestBuildAddsOpus56AsCloneOfOpus55(t *testing.T) {
	out, err := build([]byte(pinned), additions)
	if err != nil {
		t.Fatal(err)
	}
	claude := decode(t, out)["claude"]
	var ids []string
	for _, m := range claude {
		ids = append(ids, m["id"].(string))
	}
	if got := strings.Join(ids, ","); got != "claude-opus-5-5,claude-sonnet-5-5,claude-opus-5-6,claude-sonnet-5-6" {
		t.Fatalf("claude ids = %s", got)
	}
	base, m := claude[0], claude[2]
	if m["display_name"] != "Claude Opus 5.6" || base["display_name"] != "Claude Opus 5.5" {
		t.Fatalf("display names: %v / %v", m["display_name"], base["display_name"])
	}
	// Everything but id and display name equals the base.
	delete(base, "id")
	delete(base, "display_name")
	delete(m, "id")
	delete(m, "display_name")
	bb, _ := json.Marshal(base)
	mb, _ := json.Marshal(m)
	if !bytes.Equal(bb, mb) {
		t.Fatalf("clone differs from base:\n%s\n%s", mb, bb)
	}
}

func TestBuildAddsSonnet56WithAdaptiveOnlyThinking(t *testing.T) {
	out, err := build([]byte(pinned), additions)
	if err != nil {
		t.Fatal(err)
	}
	claude := decode(t, out)["claude"]
	opus, sonnet, m := claude[0], claude[1], claude[3]
	if m["id"] != "claude-sonnet-5-6" || m["display_name"] != "Claude Sonnet 5.6" {
		t.Fatalf("entry = %v", m)
	}
	// Thinking comes from Opus 5.5: no zero budget, no between_tools.
	tb, _ := json.Marshal(m["thinking"])
	ob, _ := json.Marshal(opus["thinking"])
	if !bytes.Equal(tb, ob) {
		t.Fatalf("thinking = %s, want %s", tb, ob)
	}
	// Everything else equals Sonnet 5.5.
	for _, e := range []map[string]any{sonnet, m} {
		delete(e, "id")
		delete(e, "display_name")
		delete(e, "thinking")
	}
	sb, _ := json.Marshal(sonnet)
	mb, _ := json.Marshal(m)
	if !bytes.Equal(sb, mb) {
		t.Fatalf("clone differs from base:\n%s\n%s", mb, sb)
	}
}

func TestBuildFailsWithoutThinkingSource(t *testing.T) {
	adds := []addition{{id: "claude-x", base: "claude-opus-5-5", name: "X", thinking: "claude-none"}}
	if _, err := build([]byte(pinned), adds); err == nil {
		t.Fatal("want error for missing thinking source")
	}
}

func TestBuildKeepsUnmodeledFieldsAndIsDeterministic(t *testing.T) {
	a, err := build([]byte(pinned), additions)
	if err != nil {
		t.Fatal(err)
	}
	b, err := build([]byte(pinned), additions)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("output not deterministic")
	}
	if !bytes.Contains(a, []byte(`"future_field": "a<b>&c"`)) || !bytes.Contains(a, []byte(`"meta": {`)) {
		t.Fatalf("unmodeled fields lost:\n%s", a)
	}
}

func TestBuildLeavesModelThePinAlreadyLists(t *testing.T) {
	adds := []addition{{id: "claude-sonnet-5-5", base: "claude-opus-5-5", name: "X"}}
	out, err := build([]byte(pinned), adds)
	if err != nil {
		t.Fatal(err)
	}
	claude := decode(t, out)["claude"]
	if len(claude) != 2 || claude[1]["display_name"] != "Claude Sonnet 5.5" {
		t.Fatalf("known model changed: %v", claude)
	}
}

func TestBuildFailsWithoutBase(t *testing.T) {
	adds := []addition{{id: "claude-opus-9", base: "claude-opus-8", name: "X"}}
	if _, err := build([]byte(pinned), adds); err == nil || !strings.Contains(err.Error(), "claude-opus-8") {
		t.Fatalf("err = %v, want missing base", err)
	}
	if _, err := build([]byte(`{"gemini": []}`), additions); err == nil {
		t.Fatal("catalog without claude section accepted")
	}
}

// TestStandaloneRun checks the way the image build calls the generator: a
// single file run outside any module, standard library only.
func TestStandaloneRun(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	main, in, out := filepath.Join(dir, "main.go"), filepath.Join(dir, "in.json"), filepath.Join(dir, "out.json")
	if err := os.WriteFile(main, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(in, []byte(pinned), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "main.go", in, out)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go run: %v: %s", err, b)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := build([]byte(pinned), additions)
	if !bytes.Equal(got, want) {
		t.Fatal("standalone output differs from build()")
	}
}
