## ADDED Requirements

### Requirement: Preis für Claude Opus 5.6
Der Meter SHALL `claude-opus-5-6` mit den Listenpreisen von `claude-opus-5-5` bewerten und nicht auf das Präfix `claude-opus-5` zurückfallen.

#### Scenario: Opus 5.6 wie Opus 5.5
- **WHEN** Tokens für `claude-opus-5-6` bewertet werden
- **THEN** gelten Input $4, Output $20, Cache-Read $0.20 und Cache-Write $5 pro Million Tokens
