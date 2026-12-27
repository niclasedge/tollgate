# Proposal

Issue: [#140 Proxy: GET /status für Skripte mit Client-Key](https://github.com/niclasedge/tollgate/issues/140)

## Why

Den Abo-Stand (aktiver Account, 5-h- und 7-Tage-Fenster, Auth-Zustand) zeigt bisher nur das Frontend hinter dem Admin-Token. Skripte und Statuszeilen auf den Clients haben nur `ANTHROPIC_BASE_URL` und `ANTHROPIC_AUTH_TOKEN`. Mit diesen beiden Werten sollen sie den Stand abrufen können, ohne Admin-Token und ohne eigenen Zugang zu Anthropic.

## What Changes

- Neuer Endpunkt `GET /status` am Proxy-Port. Er verlangt einen gültigen Client-Key (`Authorization: Bearer` oder `x-api-key`), ohne Key 401 im Anthropic-Fehlerformat. Der Pfad wird nicht an CLIProxyAPI weitergeleitet.
- Antwort JSON: `active` (ein Account oder `null`) und `inactive` (Liste) mit Name, E-Mail, Account-Status, `auth` (`valid`, `expired`, `relogin`, `unknown`), `relogin_required`, `five_hour`/`seven_day` (`utilization` in %, `resets_at`, `resets_in_min`, `observed_at` je Fenster), `observed_at` und `error`.
- `?format=text`: eine Zeile je Account für Shell und Statuszeilen.
- Die Werte kommen aus `accounts.Manager.Usage` wie im Frontend (5-min-Cache, kein Wechsel, keine Token-Dateien).
- Ohne Account-Verwaltung (kein Management-Key) antwortet `/status` mit 503.

## Capabilities

### New Capabilities

- `client-status`: Abo-Stand für Clients über den Client-Key.

## Impact

- `internal/status/` (neu), `internal/server/server.go` (Route, Option), `internal/server/status.go` (neu), `cmd/tollgate/main.go` (Verdrahtung), `docs/DEPLOY.md`, Tests.
