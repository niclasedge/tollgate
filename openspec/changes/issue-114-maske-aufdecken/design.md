## Kontext
Die Redact-Stufe kennt den Klarwert nur im RAM des Requests (`pipeline.Request.Placeholders`, ADR-0006). Die Treffer des Traces (`pipeline.StageTrace.Matches`) tragen Typ, Regel und Platzhalter. Beides liegt im Proxy nach `runner.Run` vor. ADR-0018 erlaubt, daraus eine Zuordnung für höchstens 1 h im RAM zu halten.

## Entscheidung
- **Ablegen:** `server.serveProxy` ruft nach `runner.Run` `Revealer.Remember(traceID, matches, placeholders)` mit den Treffern der Stufe `redact`. Nur lesend; Request und Upstream-Body bleiben unverändert.
- **Speicher (`internal/reveal.Store`):** Map `(trace, placeholder) → {typ, value, expires}` plus Einfügereihenfolge. `Remember` und `Lookup` entfernen zuerst abgelaufene Einträge von vorn. Ein Timer entfernt abgelaufene Einträge auch ohne Verkehr. Volle Obergrenze (10 000 Einträge, 16 MiB) verdrängt den ältesten Eintrag. Jeder Wert wird kopiert, damit der Eintrag nicht den ganzen Textblock hält. Werte über 16 KiB, die Listentypen, `private_key` und PEM- und PGP-Private-Keys unter anderem Typ werden übersprungen. Ein bereits vorhandener Schlüssel bleibt unverändert (erste Ablage zählt). Die Uhr ist über `Options.Now` injizierbar; Tests laufen ohne Schlafen.
- **Endpunkt:** `POST /api/reveal`, Body höchstens 1 KiB, `{"trace_id","placeholder"}`. Trace-ID 1–64 Zeichen, Platzhalter nach Grammatik aus ADR-0006, sonst `400`. Treffer: `200 {"value"}`; sonst `404 {"error":"nicht mehr verfügbar"}`. Alle Antworten mit `Cache-Control: no-store`. Log: `reveal` bzw. `reveal unavailable` mit `type` und `placeholder`. Das Admin-Token prüft `auth.RequireAdmin` vor dem Admin-Mux wie bei allen `/api/*`-Routen.
- **Frontend:** Komponente `RevealMask` ersetzt die Masken-Zelle. `contextmenu` → `preventDefault`, `api.reveal`, Anzeige 10 s, dann wieder Maske; ein zweiter Rechtsklick startet die 10 s neu. Beim Abbau der Komponente wird der Timer gelöscht und der Wert verworfen. Für die Listentypen, `private_key` und ohne Platzhalter bleibt das Kontextmenü des Browsers aktiv und nichts wird abgefragt.

## Alternativen
Siehe ADR-0018 (DB verschlüsselt, Wert im Trace-Detail, längere TTL, Wortliste aufdeckbar: verworfen). Eigener Wert-Typ im Dashboard-Paket statt eigenem Paket: verworfen, Speicher und Endpunkt gehören zusammen und bleiben so vom Store getrennt.

## Risiken
- Klartext bis 1 h im Prozessspeicher (Speicherabzug). Gedeckelt durch TTL und Obergrenze.
- Cache: keine Wirkung, der Speicher liest nur; der Cache-Test in `cmd/tollgate` bleibt unverändert grün.
