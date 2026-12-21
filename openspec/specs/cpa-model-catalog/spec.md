# cpa-model-catalog Specification

## Purpose
Claude-Modelle, die der eingebettete Katalog am CPA-Pin noch nicht kennt, über eine im Image-Build erzeugte Katalogdatei nutzbar machen, ohne CPA zu patchen (ADR-0023).

## Requirements

### Requirement: Katalogdatei mit fehlenden Modellen
Der CPA-Image-Build SHALL aus dem eingebetteten Katalog am Pin eine Katalogdatei erzeugen, die CPA über `models.catalog` lädt. Modelle, die der Pin nicht kennt, ergänzt die Datei als Klon eines eingebetteten Eintrags derselben Generation, bei dem sich nur ID, Anzeigename und, wo die Tabelle es verlangt, der Thinking-Block eines benannten Eintrags ändern.

#### Scenario: Opus 5.6 fehlt am Pin
- **WHEN** der eingebettete Katalog `claude-opus-5-6` nicht enthält
- **THEN** enthält die Katalogdatei `claude-opus-5-6` genau einmal, mit den Werten von `claude-opus-5-5` und dem Anzeigenamen `Claude Opus 5.6`

#### Scenario: Sonnet 5.6 mit nur adaptivem Thinking
- **WHEN** der eingebettete Katalog `claude-sonnet-5-6` nicht enthält
- **THEN** enthält die Katalogdatei `claude-sonnet-5-6` genau einmal, mit den Werten von `claude-sonnet-5-5`, dem Anzeigenamen `Claude Sonnet 5.6` und dem Thinking-Block von `claude-opus-5-5`, also ohne `zero_allowed` und ohne `between_tools`

#### Scenario: Upstream bettet das Modell ein
- **WHEN** der eingebettete Katalog ein Tabellenmodell bereits enthält
- **THEN** übernimmt die Katalogdatei diesen Eintrag unverändert

#### Scenario: Basis fehlt
- **WHEN** der Basiseintrag oder die Thinking-Quelle eines Tabellenmodells am Pin fehlt
- **THEN** bricht der Image-Build ab

#### Scenario: Deterministische Ausgabe
- **WHEN** der Generator zweimal mit demselben Katalog läuft
- **THEN** sind beide Ausgaben Byte für Byte gleich, und nicht modellierte Felder bleiben erhalten
