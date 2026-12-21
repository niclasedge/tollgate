# Tasks

## 1. Umsetzung

- [x] 1.1 Generator mit Tests: Klon nur mit neuer ID und neuem Namen, unbekannte Felder bleiben, deterministisch, bekanntes Modell unverändert, Abbruch ohne Basis, eigenständiger `go run`.
- [x] 1.2 Dockerfile und `make cpa` erzeugen den Katalog; `config.yaml` setzt `models.catalog`.
- [x] 1.3 Der Smoke-Test lädt den Katalog über `POST /v8/management/models/refresh`.
- [x] 1.4 Meter-Preis `claude-opus-5-6` mit Test.
- [x] 1.5 `claude-sonnet-5-6` im Katalog (Thinking von Opus 5.5) und im Meter, mit Tests.
- [x] 1.6 ADR-0023, ADR-Index, `UPSTREAM.md`, `NOTICE.md`.

## 2. Abschluss

- [ ] 2.1 `make test` und `make lint` grün; Image neu gebaut und per IaC auf dem pi4 deployt; Anfragen an `claude-opus-5-6` und `claude-sonnet-5-6` liefern 200.
