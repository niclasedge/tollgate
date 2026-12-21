# meter Specification

## Purpose
Erfassung der vom Upstream gemeldeten Token-Nutzung je Anfrage und ihre Bewertung mit den Listenpreisen pro Modell.

## Requirements

### Requirement: Usage aus der Antwort

Für `/v1/messages` SHALL tollgate die vom Upstream gemeldete `usage` (`input_tokens`, `output_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens`) im Trace speichern, bei JSON-Antworten aus dem Feld `usage` und bei SSE aus `message_start` und `message_delta`. Die Antwort an den Client MUST byte-gleich bleiben. Fehlt `usage`, MUST der Trace ohne Usage abgeschlossen werden.

#### Scenario: Nicht gestreamte Antwort
- **WHEN** der Upstream eine JSON-Antwort mit `usage` liefert
- **THEN** erhält der Client dieselben Bytes, und der Trace enthält alle vier Werte.

#### Scenario: Gestreamte Antwort über Chunk-Grenzen
- **WHEN** der Upstream `message_start` mit Eingabe-Usage und `message_delta` mit `output_tokens` sendet, jeweils über zwei Chunks verteilt
- **THEN** ist der Stream beim Client unverändert, und der Trace enthält Eingabe und Cache aus `message_start` sowie die Ausgabe aus `message_delta`.

#### Scenario: count_tokens wird nicht gemessen
- **WHEN** ein Client `/v1/messages/count_tokens` aufruft
- **THEN** speichert der Trace keine Usage.

### Requirement: Kosten pro Modell

tollgate SHALL die Kosten einer Usage aus den Listenpreisen des Modells in Nano-USD berechnen, wobei das längste an einer Grenze endende Modell-Präfix gilt. Für ein unbekanntes Modell MUST die Berechnung „unbekannt“ melden statt eines Werts. Hat ein Modell nach Prompt-Länge gestaffelte Preise, SHALL die niedrigste Stufe gelten; die Kosten sind dann eine Untergrenze.

#### Scenario: Opus 5.5
- **WHEN** je eine Million Eingabe-, Ausgabe-, Cache-Read- und Cache-Write-Tokens für `claude-opus-5-5` bewertet werden
- **THEN** ergibt sich 29,20 USD.

#### Scenario: Haiku 5.5
- **WHEN** je eine Million Eingabe-, Ausgabe-, Cache-Read- und Cache-Write-Tokens für `claude-haiku-5-5` bewertet werden
- **THEN** ergibt sich 0,735 USD (Stufe bis 100K Prompt-Tokens).

#### Scenario: Unbekanntes Modell
- **WHEN** ein Modell keinem Präfix entspricht
- **THEN** meldet die Berechnung keine Kosten.

### Requirement: Schätzung und Usage im Log

tollgate SHALL vor dem Weiterleiten die Token-Schätzung und nach der Antwort Usage und Kosten loggen. Die Logzeilen MUST nur Zahlen, Modell und Trace-ID enthalten, keine Inhalte.

#### Scenario: Logzeile nach der Antwort
- **WHEN** eine Anfrage mit Usage abgeschlossen ist
- **THEN** steht im Log eine Zeile `request metered` mit Trace-ID, Modell, Status, den vier Token-Werten und, falls bekannt, `cost_nano_usd`.

### Requirement: Abo-Limits aus Antwort-Headern

`meter.ParseLimits` SHALL aus den Headern `Anthropic-Ratelimit-Unified-Status`, `-Reset`, `-Representative-Claim`, `-5h-Utilization`, `-5h-Reset`, `-5h-Status`, `-7d-Utilization`, `-7d-Reset` und `-7d-Status` einen Stand bilden und `false` liefern, wenn keiner davon vorhanden ist. Ungültige Zahlen und Zeiten MUST als unbekannt gelten, nicht als 0. Resets SHALL als Unix-Sekunden oder RFC 3339 gelesen werden. `meter.LimitTracker` SHALL nebenläufig sicher den letzten Stand mit Zeitpunkt der Messung halten, und eine Antwort ohne diese Header MUST NOT den Stand löschen.

#### Scenario: Vollständige Header
- **WHEN** eine Antwort `5h-Utilization: 0.42`, `5h-Reset: 1790000000` und `5h-Status: allowed` trägt
- **THEN** liefert `ParseLimits` Auslastung 0.42, Reset 1790000000 als Zeit und Status `allowed` für das 5-Stunden-Fenster.

#### Scenario: Kaputte und fehlende Werte
- **WHEN** `7d-Utilization: abc` gesendet wird oder kein Unified-Header vorhanden ist
- **THEN** ist die Wochen-Auslastung unbekannt beziehungsweise `ParseLimits` liefert `false`, und der Tracker behält den vorigen Stand.

### Requirement: Cache-Ersparnis

tollgate SHALL die Ersparnis durch Cache-Lesen einer Usage als `cache_read · (Preis Eingabe − Preis Cache-Lesen)` in Nano-USD ganzzahlig berechnen. Cache-Schreiben MUST NOT eingehen. Für ein unbekanntes Modell MUST die Berechnung „unbekannt“ melden statt eines Werts.

#### Scenario: Opus 5.5
- **WHEN** eine Million Cache-Read-Tokens für `claude-opus-5-5` bewertet werden
- **THEN** ergibt sich eine Ersparnis von 3,80 USD.

#### Scenario: Unbekanntes Modell
- **WHEN** ein Modell keinem Präfix entspricht
- **THEN** meldet die Berechnung keine Ersparnis.

### Requirement: Preis für Claude Opus 5.6
Der Meter SHALL `claude-opus-5-6` mit den Listenpreisen von `claude-opus-5-5` bewerten und nicht auf das Präfix `claude-opus-5` zurückfallen.

#### Scenario: Opus 5.6 wie Opus 5.5
- **WHEN** Tokens für `claude-opus-5-6` bewertet werden
- **THEN** gelten Input $4, Output $20, Cache-Read $0.20 und Cache-Write $5 pro Million Tokens

### Requirement: Preis für Claude Sonnet 5.6
Der Meter SHALL `claude-sonnet-5-6` mit den Listenpreisen von `claude-sonnet-5-5` bewerten und nicht auf das Präfix `claude-sonnet-5` zurückfallen.

#### Scenario: Sonnet 5.6 wie Sonnet 5.5
- **WHEN** Tokens für `claude-sonnet-5-6` bewertet werden
- **THEN** gelten Input $2, Output $10, Cache-Read $0.10 und Cache-Write $2.50 pro Million Tokens
