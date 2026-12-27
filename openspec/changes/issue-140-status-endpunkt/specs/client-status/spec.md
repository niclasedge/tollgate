## ADDED Requirements

### Requirement: Abo-Stand über den Client-Key

tollgate SHALL unter `GET /status` am Proxy-Port den Abo-Stand ausliefern. Der Endpunkt MUST einen gültigen Client-Key verlangen (dieselbe Prüfung wie der Proxy) und MUST ohne gültigen Key mit 401 `authentication_error` im Anthropic-Fehlerformat antworten. `/status` MUST NOT an CLIProxyAPI weitergeleitet werden.

#### Scenario: Ohne gültigen Key
- **WHEN** ein Client `GET /status` ohne oder mit ungültigem Key aufruft
- **THEN** erhält er 401 `authentication_error`, und es werden keine Account-Daten gelesen.

#### Scenario: Keine Account-Verwaltung
- **WHEN** tollgate ohne Management-Key läuft und ein Client mit gültigem Key `GET /status` aufruft
- **THEN** erhält er 503 `api_error`.

### Requirement: Inhalt des Abo-Stands

Die Antwort MUST den aktiven Account unter `active` (oder `null`) und alle übrigen unter `inactive` führen, je Account mit Name, E-Mail, Status, `auth`, `relogin_required`, `five_hour` und `seven_day` (`utilization` in Prozent, `resets_at` als RFC 3339, `resets_in_min` als ganze Minuten ab Anfragezeit, nie negativ), `observed_at` und `error`. `relogin_required` MUST genau dann wahr sein, wenn der Token-Zustand `relogin` ist. Die Antwort MUST NOT Token-Dateien oder Zugangsdaten enthalten.

#### Scenario: Abfrage mit Client-Key
- **WHEN** ein Client `GET /status` mit gültigem Client-Key aufruft und ein aktiver sowie ein inaktiver Account mit Messstand vorhanden sind
- **THEN** erhält er 200 JSON mit `active` und einem Eintrag in `inactive`, je mit Auslastung und Minuten bis zum Reset beider Fenster, und der Upstream wird nicht aufgerufen.

#### Scenario: Account muss neu angemeldet werden
- **WHEN** der Token-Zustand eines Accounts `relogin` ist
- **THEN** trägt sein Eintrag `auth: "relogin"` und `relogin_required: true`.

### Requirement: Messzeitpunkt je Fenster

Jedes Fenster mit Auslastung MUST zusätzlich ein eigenes `observed_at` tragen, gefüllt aus dem Messzeitpunkt des Fensters, sonst aus dem des Snapshots; ein Fenster ohne Auslastung trägt keines.

#### Scenario: Nur der Wochenwert ist alt
- **WHEN** der 5-h-Wert frisch und der 7-Tage-Wert älter gemessen ist
- **THEN** trägt `seven_day.observed_at` den älteren und `five_hour.observed_at` den frischen Messzeitpunkt.

### Requirement: Textformat des Abo-Stands

Mit `?format=text` SHALL tollgate eine Textzeile je Account liefern, der aktive zuerst.

#### Scenario: Textformat
- **WHEN** ein Client `GET /status?format=text` aufruft
- **THEN** erhält er `text/plain` mit einer Zeile je Account, der aktive zuerst, mit Prozent und Minuten bis zum Reset je Fenster.
