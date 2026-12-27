# ADR-0018: Maske aufdecken, Klarwert höchstens 1 h im RAM

- **Status:** Angenommen (Entscheidung Niclas, 2026-10-05, Issue #114)
- **Datum:** 2026-10-05
- **Issue:** #114

## Kontext

Seit #112 zeigen Live-Timeline und „Letzte Redactions“ je Platzhalter eine Maske
(`n•••@f•••.de`). Wer prüfen will, ob ein Treffer echt oder ein Fehlalarm war, braucht
gelegentlich den Wert selbst. Bisher gilt:

- AGENTS.md: *„In Logs, DB und Frontend landen nur redigierte Daten, nie Klartext-Geheimnisse.“*
- ADR-0006: Die Zuordnung `Platzhalter → Wert` lebt nur im RAM des Requests und wird nach
  dem Antwort-Stream verworfen.
- ADR-0009: Kein Klartext in Traces, Logs, Konfigurationsdiffs und `/api/*`-Antworten; der
  Leck-Test (#17) prüft das.

Der Nutzer hat am 2026-10-05 entschieden: Klarwert nur im RAM, TTL 1 h, Admin-Token, Anzeige
10 s per Rechtsklick auf die Maske.

## Entscheidung

### RAM-Zuordnung

- Nach der Pipeline legt der Proxy für jeden Treffer der Redact-Stufe den Eintrag
  `(Trace-ID, Platzhalter) → (Typ, Klarwert)` in einem prozesslokalen Speicher ab
  (Paket `internal/reveal`). Quelle sind die Treffer des Traces und die Zuordnung des
  Requests aus ADR-0006; der Request selbst und die Upstream-Bodies ändern sich nicht.
- **TTL 1 h** ab dem Ablegen. Ein Timer entfernt abgelaufene Einträge auch ohne weiteren
  Verkehr. Entfernt heißt: nicht mehr referenziert; Go überschreibt freigegebenen Speicher
  nicht sofort.
- Jeder Eintrag hält eine **eigene Kopie** des Werts, nie den umgebenden Text.
- **Obergrenze 10 000 Einträge und 16 MiB** in Summe der Werte, älteste zuerst verdrängt;
  Werte über 16 KiB werden nicht abgelegt.
- **Ausgenommen** sind die Listentypen `word`, `kunde`, `vorname` und `nachname` (selbst
  vertraulich, ADR-0009, ADR-0021) und `private_key`, dazu jeder Wert mit einem
  PEM- oder PGP-Private-Key, auch wenn eine eigene Regel ihn unter anderem Typ findet. Für sie
  entsteht nie ein Eintrag. Anders kodierte Schlüssel erkennt das nicht.
- Nichts davon wird persistiert, geloggt, per SSE verteilt oder im Trace-Detail
  ausgeliefert. Ein Neustart leert den Speicher.

### Endpunkt

- `POST /api/reveal` mit `{"trace_id": …, "placeholder": …}` hinter dem Admin-Token
  (ADR-0009). Ohne Token `401`.
- Antwort `200 {"value": …}` mit `Cache-Control: no-store`, genau ein Wert.
- Unbekannt, abgelaufen, ausgenommen oder nach Neustart: `404 {"error": "nicht mehr verfügbar"}`.
- Ungültiger Body oder Platzhalter außerhalb der Grammatik aus ADR-0006: `400`.
- Protokolliert wird nur der Zugriff mit Typ und Platzhalter, nie der Wert.

### Frontend

- Rechtsklick (`contextmenu`) auf die Maske in der Timeline oder in „Letzte Redactions“
  fragt den Wert ab und zeigt ihn 10 s an Stelle der Maske, danach wieder die Maske. Der
  Wert liegt nur im Komponenten-Zustand und wird nach Ablauf verworfen.
- Fehler (z. B. „nicht mehr verfügbar“) erscheinen ebenso 10 s an der Stelle.
- Für die ausgenommenen Typen gibt es kein Aufdecken.

### Harte Regel

Die Regel in AGENTS.md wird präzisiert: Logs, DB und Frontend enthalten nur redigierte Daten.
Ausnahmen sind dieser Reveal-Weg (Klarwert höchstens 1 h im RAM, nur auf ausdrückliche
Anfrage im Frontend) und das Bearbeiten der Namenslisten (ADR-0021). ADR-0006 und ADR-0009 gelten sonst unverändert.

## Alternativen

- **Klarwert verschlüsselt in der DB:** überlebt Neustarts, aber dann liegt Klartext auf
  der Platte, auch im WAL; ein Schlüsselleck legte die gesamte Historie frei. Verworfen.
- **Klarwert im Trace-Detail mitliefern:** landete im Browser-Cache und in jeder
  Detailantwort. Verworfen.
- **Längere TTL oder unbegrenzt:** vergrößert das Zeitfenster für Speicherabzüge ohne
  erkennbaren Nutzen; die Prüfung erfolgt typischerweise kurz nach der Anfrage.
- **Wortliste aufdeckbar:** Die Wortliste ist selbst vertraulich (ADR-0009). Verworfen.

## Konsequenzen

- Geheimnisse liegen bis zu 1 h im RAM statt nur für die Dauer des Requests. Ein
  Speicherabzug des Prozesses kann sie enthalten.
- Wer das Admin-Token hat, kann Werte der letzten Stunde abrufen. Das Token schützt
  ohnehin Konfiguration und Wortliste.
- Der Leck-Test (#17) ruft den Endpunkt auf und prüft danach DB, WAL, Logs, SSE und alle
  anderen Endpunkte weiterhin auf Kanarienwerte.

## Quellen

- `internal/redact/stage.go` (Treffer und Zuordnung), `internal/redact/mask.go` (#112).
- ADR-0006, ADR-0009.
