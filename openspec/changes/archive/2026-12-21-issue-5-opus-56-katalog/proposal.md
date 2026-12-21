# Proposal

Issue: [#5 CPA: claude-opus-5-6 über lokale Katalogdatei ergänzen](https://github.com/niclasedge/tollgate/issues/5)

## Why

Claude Opus 5.6 und Claude Sonnet 5.6 sind erschienen. CPA am Pin v8.0.63 kennt beide Modelle nicht und antwortet lokal mit 400. Auch kein neueres CPA-Release, CPA-`main` oder der entfernte Katalog führt es (Stand 2026-12-21). Das ADR-0020-Overlay würde am Pin beim Start überschrieben, weil CPA den eingebetteten Katalog im `-local-model`-Modus neu veröffentlicht.

## What Changes

- Neuer Generator `deploy/cliproxyapi/catalog/main.go`: Im Image-Build erzeugt er aus dem eingebetteten `models.json` am Pin eine Katalogdatei und hängt `claude-opus-5-6` als Klon von `claude-opus-5-5` und `claude-sonnet-5-6` als Klon von `claude-sonnet-5-5` mit nur adaptivem Thinking an.
- `config.yaml` setzt `models.catalog` auf `/usr/share/cli-proxy-api/models.json`. `make cpa` schreibt `bin/models.json`, und der Smoke-Test lädt die Datei über die Management-API.
- Meter: Opus 5.6 kostet so viel wie Opus 5.5, Sonnet 5.6 so viel wie Sonnet 5.5.
- ADR-0023, `UPSTREAM.md`, `NOTICE.md`.

## Impact

- Neue Capability `cpa-model-catalog`, neues Szenario in `meter`.
- Ein-Weg-Türen: `deploy/cliproxyapi/Dockerfile` (Generator-Schritt, Katalog im Image) und `Makefile` (Target `cpa`).
- Routing, Cloaking und Egress bleiben unverändert; der CPA-Code bleibt ungepatcht.
