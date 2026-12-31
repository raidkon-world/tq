# tq ஆவணங்கள்

`tq` [`jq`](https://jqlang.org/) பாணியிலான கட்டளை வரி செயலி. இது கட்டமைக்கப்பட்ட உள்ளீட்டில் **jq 1.8.1** வடிகட்டியைப் பயன்படுத்தி முடிவை நிலையான வெளியீட்டில் எழுதுகிறது.

`jq` போலல்லாமல், `tq` **JSON, TOML, YAML மற்றும் CSV** படிக்க முடியும். வடிகட்டி மொழி, கொடிகள் மற்றும் வெளியேறும் குறியீடுகள் jq 1.8.1ஐப் பின்பற்றுகின்றன. இயந்திரம் உண்மையான `libjq` நூலகம், எனவே தொகுதிகள், `inputs`, `halt_error`, `--stream` மற்றும் பிற jq அம்சங்கள் `jq` போலவே செயல்படுகின்றன.

## பொருளடக்கம்

1. [நிறுவல்](installation.md)
2. [பயன்பாடு](usage.md)
3. [கட்டளை வரி குறிப்பு](cli.md)
4. [மேம்பாடு, சோதனைகள் மற்றும் வெளியீடுகள்](development.md)

## tq என்ன செய்கிறது

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- இயல்பு உள்ளீடு JSON, `jq` போல.
- `.toml`, `.yaml`, `.yml` அல்லது `.csv` இல் முடியும் கோப்புகள் தானாகக் கண்டறியப்படும்.
- இயல்பு வெளியீடு JSON. YAML, TOML மற்றும் CSV வெளியீடு கொடிகள் மூலம் கிடைக்கும்.
- JSON உள்ளீடு JSONC குறிப்புகளை (`//` மற்றும் `/* */`) ஏற்கும். அதே வடிவ JSONC/TOML/YAML வெளியீடு குறிப்புகளை வைத்திருக்கும். `-i` கோப்புகளை அதே இடத்தில் திருத்தும்.
- வடிகட்டி மொழி jq. மொழிக்கே [jq கையேடு](https://jqlang.org/manual/) பார்க்கவும்.

## விரைவு எடுத்துக்காட்டுகள்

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

## திட்டத் தகவல்

| உருப்படி | மதிப்பு |
|------|--------|
| மொழி | Go 1.27+ with CGO |
| jq இயந்திரம் | libjq 1.8.1 |
| உள்ளீட்டு வடிவங்கள் | JSON, TOML, YAML, CSV |
| வெளியீட்டு வடிவங்கள் | JSON (இயல்பு), TOML, YAML, CSV |
| உரிமம் | MIT |
| களஞ்சியம் | https://github.com/raidkon-world/tq |

## பிற மொழிகள்

அனைத்து மொழிபெயர்ப்புகளுக்கும் [ஆவண அட்டவணை](../README.md) பார்க்கவும்.
