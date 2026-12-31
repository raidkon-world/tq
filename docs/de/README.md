# tq-Dokumentation

`tq` ist ein Kommandozeilenprozessor im Stil von [`jq`](https://jqlang.org/). Er wendet einen **jq-1.8.1**-Filter auf strukturierte Eingabe an und schreibt das Ergebnis auf die Standardausgabe.

Anders als `jq` kann `tq` **JSON, TOML, YAML und CSV** lesen. Filtersprache, Optionen und Exit-Codes folgen jq 1.8.1. Die Engine ist die echte Bibliothek `libjq`, daher verhalten sich Module, `inputs`, `halt_error`, `--stream` und andere jq-Funktionen wie in `jq`.

## Inhalt

1. [Installation](installation.md)
2. [Verwendung](usage.md)
3. [Kommandozeilenreferenz](cli.md)
4. [Entwicklung, Tests und Releases](development.md)

## Was tq tut

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Die Standardeingabe ist JSON, wie bei `jq`.
- Dateien mit den Endungen `.toml`, `.yaml`, `.yml` oder `.csv` werden automatisch erkannt.
- Die Standardausgabe ist JSON. YAML-, TOML- und CSV-Ausgabe sind über Optionen verfügbar.
- JSON-Eingabe akzeptiert JSONC-Kommentare (`//` und `/* */`). Gleichformatige JSONC/TOML/YAML-Ausgabe behält Kommentare. `-i` bearbeitet Dateien an Ort und Stelle.
- Die Filtersprache ist jq. Die Sprache selbst steht im [jq-Handbuch](https://jqlang.org/manual/).

## Kurze Beispiele

```bash
echo '[3, 1, 4, 1, 5]' | tq -c 'map(select(. > 2))'
# [3,4,5]

tq -c '.name' config.toml
tq -c '.database.host' values.yaml
tq -c 'map(.price | tonumber) | add' prices.csv

tq --yaml-input --yaml-output '.items[]' < data.yaml
tq --toml-input '.database.host' config.toml
tq --csv-input -c 'map(.price | tonumber) | add' prices.csv
```

## Projektdaten

| Eintrag | Wert |
|------|--------|
| Sprache | Go 1.27+ with CGO |
| jq-Engine | libjq 1.8.1 |
| Eingabeformate | JSON, TOML, YAML, CSV |
| Ausgabeformate | JSON (Standard), TOML, YAML, CSV |
| Lizenz | MIT |
| Repository | https://github.com/raidkon-world/tq |

## Weitere Sprachen

Alle Übersetzungen stehen im [Dokumentationsindex](../README.md).
