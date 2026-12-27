## ADDED Requirements
### Requirement: Klarwert nur im RAM mit TTL
Der Proxy SHALL nach der Pipeline je Treffer der Redact-Stufe die Zuordnung Trace-ID und Platzhalter zu Typ und Klarwert in einem prozesslokalen RAM-Speicher ablegen. Ein Eintrag MUST nach 1 h unabrufbar und auch ohne weiteren Verkehr aus dem Speicher entfernt sein. Die Zuordnung MUST NOT in DB, Log, SSE oder Trace-Detail gelangen, und der Body an Upstream MUST bytegleich bleiben.

#### Scenario: Ablauf nach einer Stunde
- **WHEN** ein Treffer abgelegt wurde und die injizierte Uhr 1 h weiterläuft
- **THEN** liefert der Speicher für Trace-ID und Platzhalter keinen Wert mehr

#### Scenario: Ablauf ohne Verkehr
- **WHEN** nach dem Ablegen 1 h lang keine Anfrage eintrifft
- **THEN** hält der Speicher den Wert nicht mehr

### Requirement: Grenzen und Ausnahmen des Speichers
Der Speicher MUST höchstens 10 000 Einträge und 16 MiB Werte halten und dabei den ältesten verdrängen. Ein Eintrag MUST NOT den umgebenden Text halten. Einträge der Typen `word`, `kunde`, `vorname`, `nachname` und `private_key` sowie PEM- und PGP-Private-Keys unter anderem Typ und Werte über 16 KiB MUST NOT abgelegt werden.

#### Scenario: Obergrenze
- **WHEN** bei voller Obergrenze ein weiterer Eintrag abgelegt wird
- **THEN** ist der älteste Eintrag nicht mehr abrufbar und der neue schon

#### Scenario: Listen und private Keys ausgenommen
- **WHEN** eine Anfrage einen Eintrag der Wort- oder Namenslisten und einen Private Key enthält
- **THEN** gibt es für deren Platzhalter keinen Eintrag

### Requirement: Endpunkt zum Aufdecken
`POST /api/reveal` mit Trace-ID und Platzhalter SHALL das Admin-Token verlangen und genau einen Wert mit `Cache-Control: no-store` liefern. Ist kein Eintrag vorhanden (unbekannt, abgelaufen, ausgenommen, nach Neustart), MUST die Antwort `404` mit „nicht mehr verfügbar“ sein. Das Log MUST nur den Zugriff mit Typ und Platzhalter enthalten, nie den Wert.

#### Scenario: Ohne Admin-Token
- **WHEN** `POST /api/reveal` ohne gültiges Admin-Token aufgerufen wird
- **THEN** antwortet tollgate mit `401` und ohne Wert

#### Scenario: Aufdecken
- **WHEN** eine Anfrage mit einer erfundenen E-Mail-Adresse durch den Proxy lief und der Platzhalter mit Admin-Token angefragt wird
- **THEN** enthält die Antwort genau diese Adresse, `Cache-Control: no-store`, und das Log nennt nur Typ und Platzhalter

#### Scenario: Kein Leck nach dem Aufdecken
- **WHEN** Werte aufgedeckt wurden
- **THEN** enthalten DB, WAL, Logs, SSE und alle anderen Endpunkte weiterhin keinen Kanarienwert
