# Kommandozeilenreferenz

`tq --help` gibt die vollständige Optionsliste aus. Die Optionen entsprechen jq 1.8.1, zuzüglich Formatoptionen.

## jq-kompatible Optionen

| Option | Beschreibung |
|--------|-------------|
| `-n`, `--null-input` | `null` als einzigen Eingabewert verwenden. |
| `-R`, `--raw-input` | Jede Eingabezeile als Zeichenkette lesen. |
| `-s`, `--slurp` | Alle Eingaben in ein Array lesen. |
| `-c`, `--compact-output` | Kompaktes JSON statt formatiertem JSON. |
| `-r`, `--raw-output` | Zeichenketten ohne Anführungszeichen schreiben. |
| `--raw-output0` | Wie `-r`, und jeden Wert mit NUL beenden. |
| `-j`, `--join-output` | Wie `-r`, ohne Zeilenumbruch nach jedem Wert. |
| `-a`, `--ascii-output` | Nicht-ASCII-Zeichen maskieren. |
| `-S`, `--sort-keys` | Objektschlüssel bei der Ausgabe sortieren. |
| `-C`, `--color-output` | JSON auch außerhalb eines Terminals einfärben. |
| `-M`, `--monochrome-output` | Farbe deaktivieren. |
| `--tab` | Mit Tabulatoren einrücken. |
| `--indent n` | Mit `n` Leerzeichen einrücken (`-1` bedeutet Tabulatoren, Maximum `7`). |
| `--unbuffered` | Nach jedem Ausgabewert leeren. |
| `--stream` | Eingabe im Streaming-Verfahren parsen. |
| `--stream-errors` | Wie `--stream`, und Parse-Fehler als Arrays melden. |
| `--seq` | `application/json-seq` verwenden (RS-getrenntes JSON). |
| `-f`, `--from-file` | Den Filter aus einer Datei lesen. |
| `-L`, `--library-path dir` | Module im Verzeichnis `dir` suchen. |
| `--arg name value` | `$name` an eine Zeichenkette binden. |
| `--argjson name value` | `$name` an einen JSON-Wert binden. |
| `--slurpfile name file` | `$name` an ein Array von JSON-Werten aus `file` binden. |
| `--rawfile name file` | `$name` an den Rohinhalt von `file` binden. |
| `--args` | Die übrigen Argumente werden zu `$ARGS.positional`-Zeichenketten. |
| `--jsonargs` | Die übrigen Argumente werden zu `$ARGS.positional`-JSON-Werten. |
| `-e`, `--exit-status` | Den Exit-Code aus dem letzten Ausgabewert setzen. |
| `-b`, `--binary` | Aus jq-Kompatibilität akzeptiert. |
| `-V`, `--version` | Die Version ausgeben. |
| `--build-configuration` | Build-Informationen ausgeben. |
| `-h`, `--help` | Die Hilfe ausgeben. |
| `--` | Die Optionsauswertung beenden. |
| `--run-tests [file]` | Das jq-Testsuitenformat ausführen. |

Benannte Argumente sind auch als `$ARGS.named` verfügbar. Positionsargumente sind `$ARGS.positional`.

## tq-Formatoptionen

| Option | Beschreibung |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv` oder `auto` (Standard). |
| `--output-format f` | `json` (Standard), `toml`, `yaml` oder `csv`. |
| `--toml-input` | Gleich wie `--input-format toml`. |
| `--yaml-input` | Gleich wie `--input-format yaml`. |
| `--csv-input` | Gleich wie `--input-format csv`. |
| `--toml-output` | Gleich wie `--output-format toml`. |
| `--yaml-output` | Gleich wie `--output-format yaml`. |
| `--csv-output` | Gleich wie `--output-format csv`. |
| `--csv-no-header` | CSV als Arrays statt als Objekte behandeln. |
| `-i`, `--in-place` | Schreibt die Eingabedateien neu. Gleichformatige JSONC/TOML/YAML-Ausgabe behält Kommentare. |

## Umgebung

| Variable | Bedeutung |
|----------|---------|
| `JQ_COLORS` | Farbschema von libjq, gleiches Format wie jq. |
| `NO_COLOR` | Wenn gesetzt und nicht leer, Farbe deaktivieren, sofern `-C` nicht angegeben ist. |

## Version

```bash
tq --version
# tq-0.0.3 (jq-1.8.1)
```
