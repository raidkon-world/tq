# Nyaraka za tq

`tq` ni kichakataji cha mstari wa amri kwa mtindo wa [`jq`](https://jqlang.org/). Hutumia kichujio cha **jq 1.8.1** kwenye ingizo lililopangwa na kuandika matokeo kwenye pato la kawaida.

Tofauti na `jq`, `tq` inaweza kusoma **JSON, TOML, YAML, na CSV**. Lugha ya vichujio, bendera, na misimbo ya kutoka hufuata jq 1.8.1. Injini ni maktaba halisi ya `libjq`, hivyo moduli, `inputs`, `halt_error`, `--stream`, na vipengele vingine vya jq hufanya kazi kama katika `jq`.

## Yaliyomo

1. [Usakinishaji](installation.md)
2. [Matumizi](usage.md)
3. [Rejea ya mstari wa amri](cli.md)
4. [Maendeleo, majaribio, na matoleo](development.md)

## tq hufanya nini

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Ingizo chaguomsingi ni JSON, kama `jq`.
- Faili zinazoishia kwa `.toml`, `.yaml`, `.yml`, au `.csv` hutambuliwa kiotomatiki.
- Pato chaguomsingi ni JSON. Pato la YAML, TOML, na CSV linapatikana kupitia bendera.
- Ingizo la JSON linakubali maoni ya JSONC (`//` na `/* */`). Pato la JSONC/TOML/YAML la umbizo lile lile linahifadhi maoni. `-i` huhariri faili papo hapo.
- Lugha ya vichujio ni jq. Tazama [mwongozo wa jq](https://jqlang.org/manual/) kwa lugha yenyewe.

## Mifano ya haraka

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

## Taarifa za mradi

| Kipengee | Thamani |
|------|--------|
| Lugha | Go 1.27+ with CGO |
| Injini ya jq | libjq 1.8.1 |
| Miundo ya ingizo | JSON, TOML, YAML, CSV |
| Miundo ya pato | JSON (chaguomsingi), TOML, YAML, CSV |
| Leseni | MIT |
| Hazina | https://github.com/raidkon-world/tq |

## Lugha nyingine

Tazama [faharasa ya nyaraka](../README.md) kwa tafsiri zote.
