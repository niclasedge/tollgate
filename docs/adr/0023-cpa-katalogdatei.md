# ADR-0023: Katalogdatei für Modelle, die kein CPA-Release kennt

- **Status:** Angenommen
- **Datum:** 2026-12-21
- **Issue:** #5
- **Ergänzt:** [ADR-0022](0022-cpa-v8-0-63.md) (Folge „Neue Modelle nur über Pin-Updates“),
  [ADR-0017](0017-cpa-egress-nur-anthropic.md) (Egress bleibt unverändert)

## Kontext

Claude Opus 5.6 (`claude-opus-5-6`) ist erschienen. CPA nimmt nur Modelle aus seiner
Registry an und beantwortet unbekannte IDs lokal mit 400. Der Pin v8.0.63 kennt Opus 5.6 nicht;
ebenso wenig v8.1.35, CPA-`main` und der entfernte Katalog `router-for-me/models`
(Stand 2026-12-21). Ein Pin-Update, wie ADR-0022 es vorsieht, gibt es also noch nicht.

Das Overlay aus ADR-0020 trägt am neuen Pin nicht mehr: Mit `-local-model` veröffentlicht
CPA beim Start den eingebetteten Katalog noch einmal (`configureCatalogs` →
`publishCatalogBytes`) und ersetzt dabei die Daten, die ein `init()` ergänzt hätte. Ein
Overlay bräuchte zusätzliche Einfügestellen im CPA-Code.

Seit v8 gibt es aber `models.catalog`. Die Option lädt den Claude-Katalog aus einer
URL oder einer absoluten Datei und hat Vorrang vor `-local-model`. Eine lokale Datei wird
alle 3 h neu gelesen; ist sie ungültig oder fehlt sie, behält CPA den letzten gültigen,
also den eingebetteten Katalog.

## Entscheidung

- `deploy/cliproxyapi/catalog/main.go` (nur Standardbibliothek) liest im Image-Build das
  eingebettete `internal/registry/models/models.json` am Pin. Es hängt fehlende Modelle als
  Klon eines eingebetteten Eintrags derselben Generation an; dabei ändern sich nur ID,
  Anzeigename und, wo nötig, der Thinking-Block aus einem benannten Eintrag. Kennt der Pin das Modell schon, bleibt der Eintrag unverändert. Fehlt die
  Basis, bricht der Build ab.
- Erster Eintrag: `claude-opus-5-6` als Klon von `claude-opus-5-5`. Beide haben 1M Kontext,
  128K Ausgabe, nur adaptives Thinking von `low` bis `max` und Websuche.
- Zweiter Eintrag: `claude-sonnet-5-6` als Klon von `claude-sonnet-5-5`, aber mit dem
  Thinking-Block von `claude-opus-5-5`. Bei Sonnet 5.6 lässt sich Thinking nicht abschalten;
  `between_tools` und `disabled` geben 400. Sonnet 5.5 erlaubt beides noch.
- Das Image enthält die Datei unter `/usr/share/cli-proxy-api/models.json`; `config.yaml`
  setzt `models.catalog` darauf. `make cpa` schreibt dieselbe Datei nach `bin/models.json`,
  und der Smoke-Test lädt sie über `POST /v8/management/models/refresh`.
- Codex- und Devin-Katalog bleiben durch `-local-model` eingebettet.
- Der Meter berechnet Opus 5.6 und Sonnet 5.6 mit den Preisen von Opus 5.5 und Sonnet 5.5.
- Aus dem lizenzlosen `router-for-me/models` wird nichts übernommen. Die Datei leitet sich
  aus dem MIT-lizenzierten eingebetteten Katalog ab.

## Folgen

- Claude Code kann `claude-opus-5-6` und `claude-sonnet-5-6` über tollgate nutzen. Routing, Cloaking, Requests und
  Egress bleiben unverändert; der CPA-Code bleibt ungepatcht.
- Wie der Katalog geladen wird, ist jetzt Konfiguration. Ein Pin-Update prüft deshalb
  zusätzlich `models.catalog` und das Format von `models.json` (`UPSTREAM.md`).
- Bettet ein Pin-Update ein Modell ein, ist sein Eintrag wirkungslos und wird entfernt.
  Ist die Tabelle leer, entfallen Generator, `models.catalog` und dieses ADR wird abgelöst.
- Weitere fehlende Modelle kommen mit eigenem Issue als Eintrag in dieselbe Tabelle.
