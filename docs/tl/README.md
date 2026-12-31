# Dokumentasyon ng tq

`tq` ay isang command-line processor sa estilo ng [`jq`](https://jqlang.org/). Naglalapat ito ng filter na **jq 1.8.1** sa structured input at isinusulat ang resulta sa standard output.

Hindi tulad ng `jq`, kayang basahin ng `tq` ang **JSON, TOML, YAML, at CSV**. Ang wika ng filter, mga flag, at exit code ay sumusunod sa jq 1.8.1. Ang engine ay ang tunay na library na `libjq`, kaya ang mga module, `inputs`, `halt_error`, `--stream`, at iba pang tampok ng jq ay kumikilos tulad sa `jq`.

## Nilalaman

1. [Pag-install](installation.md)
2. [Paggamit](usage.md)
3. [Sanggunian ng command line](cli.md)
4. [Pag-develop, mga pagsubok, at mga release](development.md)

## Ano ang ginagawa ng tq

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Ang default na input ay JSON, tulad ng `jq`.
- Ang mga file na nagtatapos sa `.toml`, `.yaml`, `.yml`, o `.csv` ay awtomatikong natutukoy.
- Ang default na output ay JSON. Available ang YAML, TOML, at CSV output sa pamamagitan ng mga flag.
- Tinatanggap ng JSON input ang mga komento ng JSONC (`//` at `/* */`). Pinapanatili ng same-format na JSONC/TOML/YAML output ang mga komento. Ine-edit ng `-i` ang mga file sa lugar.
- Ang wika ng filter ay jq. Tingnan ang [manwal ng jq](https://jqlang.org/manual/) para sa wika mismo.

## Mabilis na mga halimbawa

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

## Mga katotohanan ng proyekto

| Aytem | Halaga |
|------|--------|
| Wika | Go 1.27+ with CGO |
| Engine ng jq | libjq 1.8.1 |
| Mga format ng input | JSON, TOML, YAML, CSV |
| Mga format ng output | JSON (default), TOML, YAML, CSV |
| Lisensya | MIT |
| Repository | https://github.com/raidkon-world/tq |

## Iba pang mga wika

Tingnan ang [index ng dokumentasyon](../README.md) para sa lahat ng salin.
