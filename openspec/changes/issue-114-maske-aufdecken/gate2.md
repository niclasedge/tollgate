# Gate 2
Branch `issue-114/maske-aufdecken`, gemeinsamer Workspace (geprüft wurde die Kombination aller angewendeten Branches und der uncommitteten Arbeit im Workspace, auch #115).

## Roter Vorlauf
Vor der Umsetzung (`internal/reveal` als Stub: `Remember` tut nichts, `Lookup` liefert nichts, Endpunkt `501`; `server.Options.Reveal` vorhanden, aber nicht genutzt; `RevealMask.svelte` zeigt nur die Maske):

- `internal/reveal`: `TestStoreRemembersAndExpiresAfterTTL`, `TestStoreCapEvictsOldest`, `TestStoreDefaults`, `TestStoreFirstRememberWins` rot (`Lookup = "" "" false`, `Len = 0, want 3`); `TestRevealEndpoint` rot (`reveal = 501`). `TestStoreExclusions` war schon grün (der Stub legt nichts ab).
- `internal/server`: `TestProxyRemembersRedactValuesForReveal` rot (`Lookup(<redacted:email_1>) = "" "" false`, `Len = 0, want 2`).
- `cmd/tollgate`: `TestNoPlaintextInDBLogsAndAdminAPI` rot (`Cache-Control = ""`, `reveal of <redacted:email_1> (email) = 404`, `positive control: no canary revealed`, `no reveal access log line`).
- `web/`: `pnpm exec vitest run src/reveal.test.ts`: 4 von 5 rot (Rechtsklick ändert nichts, `defaultPrevented` false, Wert in Timeline/Übersicht nicht gefunden); der Ausnahmen-Test war schon grün.

## Grün nach der Umsetzung (2026-10-05)
- `make test` mit gesetztem `TOLLGATE_REDACTOR_REPO`: `svelte-check` 0 Fehler/0 Warnungen, `pnpm test` 15 Dateien/131 Tests grün, `go test -race ./...` alle Pakete `ok`; `TestParityWithRust` läuft gegen das Rust-Repo und ist grün.
- Leck-Test: nach dem Aufdecken aller Platzhalter (Antworten bewusst nicht als Quelle) enthalten DB, WAL, SHM, Logs, SSE und alle anderen `/api/*`-Antworten keinen Kanarienwert; Wortliste `404`, ohne Token `401`.
- Cache-Test und Upstream-Body: `TestCacheStablePrefixAcrossTurns` grün, `TestProxyRemembersRedactValuesForReveal` belegt bytegleiche Upstream-Bodies mit und ohne Reveal-Speicher.
- `make lint`, `make generate` (nur neue Datei `web/src/lib/types/reveal.ts`), `make web`, `make build` grün.
- `openspec validate issue-114-maske-aufdecken --strict` grün.
- Screenshots (lokal, nicht versioniert) gegen `bin/tollgate` (127.0.0.1, `--dev-allow-any-listen`, Temp-Verzeichnis, nach Gebrauch gelöscht), Mock-Upstream, erfundene Daten: aufgedeckter Wert in Übersicht (desktop, dunkel) und Timeline (desktop, hell), „nicht mehr verfügbar“ nach Neustart (iPhone, hell). Im Zugriffslog nur `type` und `placeholder`; Demo-DB und Log ohne Klarwert.
- Kein Commit, Push oder PR.

## Nachbesserung (2026-12-27)
Ein unabhängiger Prüfer fand Lücken bei Laufzeit, Speicher und Anzeige. Neue Tests zuerst rot: `TestStoreKeepsOnlyTheValueNotTheSurroundingText`, `TestStoreCapsTotalBytes`, `TestStoreExpiresWithoutTraffic`, `TestStoreSkipsPrivateKeysOfAnyType` und zwei Fälle in `web/src/reveal.test.ts` (Zeilenwechsel in der Übersicht). Danach auf diesem Branch ab `main` grün: `make lint`, `make test` (253 Frontend-Tests, alle Go-Pakete mit `-race`), `make web`, `make build`. `TestParityWithRust` wurde übersprungen, das Rust-Programm lag nicht gebaut vor.
