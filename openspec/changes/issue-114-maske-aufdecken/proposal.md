## Why
Die Maske aus #112 zeigt, *welcher Art* ein ersetzter Wert war, aber nicht, ob der Treffer echt ist. Der Nutzer will den Klarwert gezielt prüfen können, ohne dass Klartext in DB, Log, SSE oder Trace-Detail landet (Entscheidung 2026-10-05: nur RAM, 1 h, Admin-Token). Issue: https://github.com/niclasedge/tollgate/issues/114.

## What Changes
- Neues ADR-0018; die harte Regel in AGENTS.md nennt den Reveal-Weg als Ausnahme (neben dem Bearbeiten der Namenslisten, ADR-0021).
- Neues Paket `internal/reveal`: RAM-Speicher `(Trace-ID, Platzhalter) → (Typ, Klarwert)` mit TTL 1 h, Obergrenze 10 000 Einträge und 16 MiB, injizierbarer Uhr; Listentypen und private Schlüssel werden nie abgelegt.
- Der Proxy legt nach der Pipeline die Treffer der Redact-Stufe dort ab. Upstream-Bodies bleiben bytegleich.
- Neuer Endpunkt `POST /api/reveal` hinter dem Admin-Token: genau ein Wert, `Cache-Control: no-store`, `404 „nicht mehr verfügbar“` nach Ablauf oder Neustart, Zugriffslog nur mit Typ und Platzhalter.
- Frontend: Rechtsklick auf die Maske in Live-Timeline und „Letzte Redactions“ zeigt den Wert 10 s, danach wieder die Maske; Fehler erscheinen an derselben Stelle.

## Capabilities
### New Capabilities
- `redaction-reveal`: RAM-Speicher und Endpunkt zum Aufdecken einer Maske.
### Modified Capabilities
- `frontend-views`: Aufdecken per Rechtsklick in Timeline und Übersicht.

## Impact
Branch `issue-114/maske-aufdecken`, gemeinsamer Workspace. Dateien:
- `docs/adr/0018-maske-aufdecken-ram.md`, `docs/adr/README.md`, `AGENTS.md` (ein Satz)
- `internal/reveal/store.go`, `internal/reveal/handler.go`, `internal/reveal/types.go`, `internal/reveal/store_test.go`, `internal/reveal/handler_test.go`
- `internal/server/server.go`, `internal/server/reveal_test.go`, `internal/server/server_test.go` (Option `reveal` im Test-Helfer)
- `cmd/tollgate/main.go`, `cmd/tollgate/acceptance_test.go` (Leck-Test erweitert)
- `tygo.yaml`, `web/src/lib/types/reveal.ts` (generiert)
- `web/src/lib/api.ts`, `web/src/lib/components/RevealMask.svelte`, `web/src/lib/components/Timeline.svelte` (nur Masken-Zelle), `web/src/lib/views/Home.svelte` (nur Masken-Zelle), `web/src/reveal.test.ts`
- diese Artefakte

Keine Migration, keine neue Abhängigkeit.
