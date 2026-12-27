## ADDED Requirements
### Requirement: Maske per Rechtsklick aufdecken
Ein Rechtsklick auf die Maske in der Stufen-Timeline und im Panel „Letzte Redactions“ SHALL den Klarwert über `POST /api/reveal` abfragen und ihn 10 s an Stelle der Maske zeigen, danach wieder die Maske. Ein Fehler (z. B. „nicht mehr verfügbar“) MUST ebenso 10 s an derselben Stelle erscheinen. Für die Typen `word`, `kunde`, `vorname`, `nachname` und `private_key` MUST NOT abgefragt werden. Rückt eine andere Redaction in die Zeile, MUST ein gezeigter oder noch erwarteter Wert verworfen werden.

#### Scenario: Wert für 10 s
- **WHEN** der Nutzer die Maske `n•••@e•••.org` rechts anklickt und der Endpunkt den Wert liefert
- **THEN** steht der Wert an Stelle der Maske und nach 10 s wieder die Maske

#### Scenario: Nicht mehr verfügbar
- **WHEN** der Endpunkt mit `404` „nicht mehr verfügbar“ antwortet
- **THEN** steht „nicht mehr verfügbar“ an Stelle der Maske und nach 10 s wieder die Maske

#### Scenario: Liste lädt neu
- **WHEN** ein Wert gezeigt wird und eine neue Redaction die Zeile übernimmt
- **THEN** steht in der Zeile die Maske der neuen Redaction, nicht der alte Wert
