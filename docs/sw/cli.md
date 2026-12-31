# Rejea ya mstari wa amri

`tq --help` huchapisha orodha kamili ya chaguo. Chaguo zinalingana na jq 1.8.1, pamoja na bendera za muundo.

## Chaguo zinazolingana na jq

| Chaguo | Maelezo |
|--------|-------------|
| `-n`, `--null-input` | Tumia `null` kama thamani pekee ya ingizo. |
| `-R`, `--raw-input` | Soma kila mstari wa ingizo kama mfuatano. |
| `-s`, `--slurp` | Soma ingizo zote katika safu moja. |
| `-c`, `--compact-output` | JSON fupi badala ya JSON iliyopangwa. |
| `-r`, `--raw-output` | Andika mifuatano bila alama za nukuu. |
| `--raw-output0` | Kama `-r`, na maliza kila thamani kwa NUL. |
| `-j`, `--join-output` | Kama `-r`, bila mstari mpya baada ya kila thamani. |
| `-a`, `--ascii-output` | Epuka herufi zisizo za ASCII. |
| `-S`, `--sort-keys` | Panga funguo za vitu kwenye pato. |
| `-C`, `--color-output` | Paka rangi JSON hata nje ya terminali. |
| `-M`, `--monochrome-output` | Zima rangi. |
| `--tab` | Panga kwa vichupo. |
| `--indent n` | Panga kwa nafasi `n` (`-1` maana yake vichupo, kiwango cha juu `7`). |
| `--unbuffered` | Safisha bafa baada ya kila thamani ya pato. |
| `--stream` | Changanua ingizo kwa mtindo wa mtiririko. |
| `--stream-errors` | Kama `--stream`, na ripoti hitilafu za uchanganuzi kama safu. |
| `--seq` | Tumia `application/json-seq` (JSON iliyotenganishwa na RS). |
| `-f`, `--from-file` | Soma kichujio kutoka faili. |
| `-L`, `--library-path dir` | Tafuta moduli katika saraka `dir`. |
| `--arg name value` | Funga `$name` kwa mfuatano. |
| `--argjson name value` | Funga `$name` kwa thamani ya JSON. |
| `--slurpfile name file` | Funga `$name` kwa safu ya thamani za JSON kutoka `file`. |
| `--rawfile name file` | Funga `$name` kwa maudhui ghafi ya `file`. |
| `--args` | Hoja zilizobaki huwa mifuatano ya `$ARGS.positional`. |
| `--jsonargs` | Hoja zilizobaki huwa thamani za JSON za `$ARGS.positional`. |
| `-e`, `--exit-status` | Weka msimbo wa kutoka kutoka thamani ya mwisho ya pato. |
| `-b`, `--binary` | Inakubaliwa kwa ulinganifu na jq. |
| `-V`, `--version` | Chapisha toleo. |
| `--build-configuration` | Chapisha taarifa za ujenzi. |
| `-h`, `--help` | Chapisha msaada. |
| `--` | Acha kuchanganua chaguo. |
| `--run-tests [file]` | Endesha muundo wa seti ya majaribio ya jq. |

Hoja zilizo na majina zinapatikana pia kama `$ARGS.named`. Hoja za nafasi ni `$ARGS.positional`.

## Chaguo za muundo za tq

| Chaguo | Maelezo |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv`, au `auto` (chaguomsingi). |
| `--output-format f` | `json` (chaguomsingi), `toml`, `yaml`, au `csv`. |
| `--toml-input` | Sawa na `--input-format toml`. |
| `--yaml-input` | Sawa na `--input-format yaml`. |
| `--csv-input` | Sawa na `--input-format csv`. |
| `--toml-output` | Sawa na `--output-format toml`. |
| `--yaml-output` | Sawa na `--output-format yaml`. |
| `--csv-output` | Sawa na `--output-format csv`. |
| `--csv-no-header` | Chukulia CSV kama safu badala ya vitu. |
| `-i`, `--in-place` | Huandika upya faili za ingizo. Pato la JSONC/TOML/YAML la umbizo lile lile linahifadhi maoni. |

## Mazingira

| Kigezo | Maana |
|----------|---------|
| `JQ_COLORS` | Mpango wa rangi unaotumiwa na libjq, muundo sawa na jq. |
| `NO_COLOR` | Ikiwekwa na si tupu, zima rangi isipokuwa `-C` itolewe. |

## Toleo

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
