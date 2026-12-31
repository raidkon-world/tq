# Sanggunian ng command line

Ini-print ng `tq --help` ang buong listahan ng option. Tumutugma ang mga option sa jq 1.8.1, kasama ang mga flag ng format.

## Mga option na tugma sa jq

| Option | Paglalarawan |
|--------|-------------|
| `-n`, `--null-input` | Gamitin ang `null` bilang tanging input value. |
| `-R`, `--raw-input` | Basahin ang bawat input line bilang string. |
| `-s`, `--slurp` | Basahin ang lahat ng input sa iisang array. |
| `-c`, `--compact-output` | Compact JSON sa halip na pretty-printed JSON. |
| `-r`, `--raw-output` | Isulat ang mga string nang walang quote. |
| `--raw-output0` | Tulad ng `-r`, at tapusin ang bawat value ng NUL. |
| `-j`, `--join-output` | Tulad ng `-r`, nang walang newline pagkatapos ng bawat value. |
| `-a`, `--ascii-output` | I-escape ang mga character na hindi ASCII. |
| `-S`, `--sort-keys` | Ayusin ang mga key ng object sa output. |
| `-C`, `--color-output` | Kulayan ang JSON kahit hindi terminal. |
| `-M`, `--monochrome-output` | I-disable ang kulay. |
| `--tab` | I-indent gamit ang tab. |
| `--indent n` | I-indent gamit ang `n` space (`-1` ay tab, maximum `7`). |
| `--unbuffered` | I-flush pagkatapos ng bawat output value. |
| `--stream` | I-parse ang input sa streaming na paraan. |
| `--stream-errors` | Tulad ng `--stream`, at iulat ang mga parse error bilang array. |
| `--seq` | Gamitin ang `application/json-seq` (JSON na pinaghihiwalay ng RS). |
| `-f`, `--from-file` | Basahin ang filter mula sa file. |
| `-L`, `--library-path dir` | Hanapin ang mga module sa directory na `dir`. |
| `--arg name value` | I-bind ang `$name` sa isang string. |
| `--argjson name value` | I-bind ang `$name` sa isang JSON value. |
| `--slurpfile name file` | I-bind ang `$name` sa array ng JSON value mula sa `file`. |
| `--rawfile name file` | I-bind ang `$name` sa raw na nilalaman ng `file`. |
| `--args` | Ang natitirang argument ay nagiging string ng `$ARGS.positional`. |
| `--jsonargs` | Ang natitirang argument ay nagiging JSON value ng `$ARGS.positional`. |
| `-e`, `--exit-status` | Itakda ang exit code mula sa huling output value. |
| `-b`, `--binary` | Tinatanggap para sa compatibility sa jq. |
| `-V`, `--version` | I-print ang bersyon. |
| `--build-configuration` | I-print ang impormasyon ng build. |
| `-h`, `--help` | I-print ang tulong. |
| `--` | Itigil ang pag-parse ng option. |
| `--run-tests [file]` | Patakbuhin ang format ng jq test suite. |

Available din ang named argument bilang `$ARGS.named`. Ang positional argument ay `$ARGS.positional`.

## Mga option ng format ng tq

| Option | Paglalarawan |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv`, o `auto` (default). |
| `--output-format f` | `json` (default), `toml`, `yaml`, o `csv`. |
| `--toml-input` | Pareho ng `--input-format toml`. |
| `--yaml-input` | Pareho ng `--input-format yaml`. |
| `--csv-input` | Pareho ng `--input-format csv`. |
| `--toml-output` | Pareho ng `--output-format toml`. |
| `--yaml-output` | Pareho ng `--output-format yaml`. |
| `--csv-output` | Pareho ng `--output-format csv`. |
| `--csv-no-header` | Ituring ang CSV bilang array sa halip na object. |
| `-i`, `--in-place` | Isinusulat muli ang mga input file. Pinapanatili ng same-format na JSONC/TOML/YAML output ang mga komento. |

## Kapaligiran

| Variable | Kahulugan |
|----------|---------|
| `JQ_COLORS` | Color scheme na ginagamit ng libjq, parehong format gaya ng jq. |
| `NO_COLOR` | Kung naka-set at hindi empty, i-disable ang kulay maliban kung ibinigay ang `-C`. |

## Bersyon

```bash
tq --version
# tq-0.0.1 (jq-1.8.1)
```
