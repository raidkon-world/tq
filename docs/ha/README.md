# Takardun tq

`tq` mai sarrafa layin umarni ne a salon [`jq`](https://jqlang.org/). Yana amfani da tace **jq 1.8.1** a kan shigarwa mai tsari kuma yana rubuta sakamakon zuwa fitarwa ta yau da kullum.

Ba kamar `jq` ba, `tq` na iya karanta **JSON, TOML, YAML, da CSV**. Harshen tacewa, tutoci, da lambobin fita suna bin jq 1.8.1. Injin shine ainihin ɗakin karatu na `libjq`, don haka kayayyaki, `inputs`, `halt_error`, `--stream`, da sauran fasalolin jq suna aiki kamar a `jq`.

## Abubuwan da ke ciki

1. [Shigarwa](installation.md)
2. [Amfani](usage.md)
3. [Bayani na layin umarni](cli.md)
4. [Ci gaba, gwaje-gwaje, da fitarwa](development.md)

## Abin da tq ke yi

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Shigarwar tsoho ita ce JSON, kamar `jq`.
- Fayilolin da suka ƙare da `.toml`, `.yaml`, `.yml`, ko `.csv` ana gano su ta atomatik.
- Fitarwar tsoho ita ce JSON. Fitarwar YAML, TOML, da CSV tana samuwa ta tutoci.
- Shigarwar JSON tana karɓar sharhin JSONC (`//` da `/* */`). Fitarwar JSONC/TOML/YAML mai iri ɗaya tana riƙe sharhi. `-i` yana gyara fayiloli a wurinsu.
- Harshen tacewa shine jq. Duba [littafin jq](https://jqlang.org/manual/) don harshen kansa.

## Misalai masu sauri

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

## Bayanan aikin

| Abu | Ƙima |
|------|--------|
| Harshe | Go 1.27+ with CGO |
| Injin jq | libjq 1.8.1 |
| Tsarukan shigarwa | JSON, TOML, YAML, CSV |
| Tsarukan fitarwa | JSON (tsoho), TOML, YAML, CSV |
| Lasisi | MIT |
| Ma'ajiya | https://github.com/raidkon-world/tq |

## Sauran harsuna

Duba [jerin takardu](../README.md) don duk fassarori.
