## 1. Entscheidung
- [x] 1.1 ADR-0018, Index, Satz in AGENTS.md.

## 2. Tests zuerst (Gate 2)
- [x] 2.1 `internal/reveal/store_test.go`: TTL, Obergrenze, Ausnahmen, Wertgrenze, erste Ablage zählt, injizierte Uhr.
- [x] 2.2 `internal/reveal/handler_test.go`: 401 ohne Admin-Token, 200 mit `no-store`, 404 „nicht mehr verfügbar“ (unbekannt, abgelaufen), 400 bei ungültigem Body, Log nur Typ und Platzhalter.
- [x] 2.3 `internal/server/reveal_test.go`: Proxy legt Treffer ab, Upstream-Body bytegleich mit und ohne Revealer.
- [x] 2.4 `cmd/tollgate/acceptance_test.go`: Aufdecken im Leck-Test, danach kein Kanarienwert in DB/WAL/Logs/SSE/anderen Endpunkten; Wortliste 404.
- [x] 2.5 `web/src/reveal.test.ts`: Rechtsklick → Wert, nach 10 s Maske, Fehlerfall, kein Aufruf für `word`.
- [x] 2.6 Rot-Ausgabe in `gate2.md`.

## 3. Umsetzung
- [x] 3.1 `internal/reveal` (Speicher, Endpunkt, Typen), `tygo.yaml`, `make generate`.
- [x] 3.2 Verdrahtung in `internal/server` und `cmd/tollgate/main.go`.
- [x] 3.3 `RevealMask.svelte`, `api.reveal`, Masken-Zellen in Timeline und Übersicht.

## 4. Abschluss
- [x] 4.1 `make lint`, `make test` (mit Paritätstest), `make build`, `openspec validate issue-114-maske-aufdecken --strict` grün.
- [x] 4.2 Screenshots (lokal) mit erfundenen Daten.

## 5. Nachbesserung nach unabhängiger Prüfung (2026-12-27)
- [x] 5.1 Tests zuerst: Ablauf ohne Verkehr, eigene Kopie, Summengrenze, PEM unter eigenem Typ, Zeilenwechsel in der Übersicht.
- [x] 5.2 Speicher, Übersicht, ADR, Spec, README und Architektur angeglichen.
