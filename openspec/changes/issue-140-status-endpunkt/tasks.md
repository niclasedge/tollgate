# Tasks

## 1. Umsetzung

- [x] 1.1 Tests zuerst: `internal/status` (Bericht, Minuten, Relogin, Textformat) und `internal/server/status_test.go` (Key-Pflicht, kein Upstream-Aufruf, 503 ohne Quelle).
- [x] 1.2 `internal/status`: Bericht aus `List` und `Usage`, JSON und Text.
- [x] 1.3 `server`: Route `GET /status` mit Client-Key-Prüfung, Verdrahtung in `main.go`.
- [x] 1.4 `docs/DEPLOY.md` (Client anlegen): Abfrage mit `curl` und `jq`.
- [x] 1.5 `observed_at` je Fenster (Fenster, sonst Snapshot), Test zuerst.

## 2. Abschluss

- [x] 2.1 `make test`, `make lint` grün.
- [ ] 2.2 Deployt.
