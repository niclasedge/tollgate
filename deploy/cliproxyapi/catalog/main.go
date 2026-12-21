// Command catalog writes the CLIProxyAPI model catalog that config.yaml loads
// via models.catalog (ADR-0023). It reads the embedded models.json of the
// pinned CPA source and adds the Claude models the pin lacks, each cloned from
// a same-generation embedded entry under a new id and display name.
//
// The image build runs it with only the standard library:
//
//	go run main.go <pinned models.json> <output models.json>
//
// The output is deterministic: object keys are sorted, list order is kept and
// added models follow in table order. Unknown fields pass through unchanged.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// addition is one model the pinned catalog lacks. thinking, when set, names
// the entry whose thinking block replaces the base's.
type addition struct{ id, base, name, thinking string }

// additions is fixed in order so the catalog stays byte-for-byte stable.
var additions = []addition{
	// Opus 5.6 matches Opus 5.5: 1M context, 128K output, adaptive-only
	// thinking low..max, web search.
	{id: "claude-opus-5-6", base: "claude-opus-5-5", name: "Claude Opus 5.6"},
	// Sonnet 5.6 matches Sonnet 5.5 except thinking: it cannot be turned off
	// (between_tools is a 400), so it takes Opus 5.5's adaptive-only block.
	{id: "claude-sonnet-5-6", base: "claude-sonnet-5-5", name: "Claude Sonnet 5.6", thinking: "claude-opus-5-5"},
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: catalog <pinned models.json> <output models.json>")
		os.Exit(2)
	}
	in, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, err := build(in, additions)
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalog:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[2], out, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// build returns the catalog with adds in the claude section. A model the pin
// already lists stays untouched; a missing base is an error, so the image
// build fails closed instead of shipping a catalog without the model.
func build(in []byte, adds []addition) ([]byte, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(in, &top); err != nil {
		return nil, fmt.Errorf("decode catalog: %w", err)
	}
	var claude []json.RawMessage
	if err := json.Unmarshal(top["claude"], &claude); err != nil || len(claude) == 0 {
		return nil, fmt.Errorf("catalog has no claude section")
	}
	for _, a := range adds {
		var base, thinking json.RawMessage
		known := false
		for _, raw := range claude {
			var m struct {
				ID       string          `json:"id"`
				Thinking json.RawMessage `json:"thinking"`
			}
			if err := json.Unmarshal(raw, &m); err != nil {
				return nil, fmt.Errorf("decode claude entry: %w", err)
			}
			if m.ID == a.id {
				known = true
			}
			if m.ID == a.base {
				base = raw
			}
			if a.thinking != "" && m.ID == a.thinking {
				thinking = m.Thinking
			}
		}
		if known {
			continue
		}
		if base == nil {
			return nil, fmt.Errorf("base %s for %s missing", a.base, a.id)
		}
		if a.thinking != "" && thinking == nil {
			return nil, fmt.Errorf("thinking source %s for %s missing", a.thinking, a.id)
		}
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(base, &entry); err != nil {
			return nil, fmt.Errorf("decode %s: %w", a.base, err)
		}
		entry["id"], _ = json.Marshal(a.id)
		entry["display_name"], _ = json.Marshal(a.name)
		if thinking != nil {
			entry["thinking"] = thinking
		}
		clone, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		claude = append(claude, clone)
	}
	section, err := json.Marshal(claude)
	if err != nil {
		return nil, err
	}
	top["claude"] = section
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(top); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
