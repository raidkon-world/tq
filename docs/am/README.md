# የtq ሰነዶች

`tq` በ[`jq`](https://jqlang.org/) ዘይቤ የትዕዛዝ መስመር አቀናባሪ ነው። በተዋቀረ ግቤት ላይ **jq 1.8.1** ማጣሪያ ይተገብራል እና ውጤቱን ወደ መደበኛ ውጤት ይጽፋል።

ከ`jq` በተለየ `tq` **JSON፣ TOML፣ YAML እና CSV** ማንበብ ይችላል። የማጣሪያ ቋንቋ፣ ባንዲራዎች እና የመውጫ ኮዶች jq 1.8.1ን ይከተላሉ። ሞተሩ እውነተኛው `libjq` ቤተ-መጽሐፍት ነው፣ ስለዚህ ሞጁሎች፣ `inputs`፣ `halt_error`፣ `--stream` እና ሌሎች የjq ባህሪያት እንደ `jq` ይሰራሉ።

## ይዘት

1. [መጫን](installation.md)
2. [አጠቃቀም](usage.md)
3. [የትዕዛዝ መስመር ማጣቀሻ](cli.md)
4. [ልማት፣ ሙከራዎች እና ልቀቶች](development.md)

## tq ምን ያደርጋል

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- ነባሪ ግቤት JSON ነው፣ እንደ `jq`።
- በ`.toml`፣ `.yaml`፣ `.yml` ወይም `.csv` የሚያልቁ ፋይሎች በራስ-ሰር ይታወቃሉ።
- ነባሪ ውጤት JSON ነው። የYAML፣ TOML እና CSV ውጤት በባንዲራዎች ይገኛል።
- የJSON ግቤት የJSONC አስተያየቶችን (`//` እና `/* */`) ይቀበላል። ተመሳሳይ ቅርጸት ያለው የJSONC/TOML/YAML ውጤት አስተያየቶችን ይጠብቃል። `-i` ፋይሎችን በቦታው ያርማል።
- የማጣሪያ ቋንቋ jq ነው። ለቋንቋው ራሱ [የjq መመሪያ](https://jqlang.org/manual/) ይመልከቱ።

## ፈጣን ምሳሌዎች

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

## የፕሮጀክት መረጃ

| ንጥል | እሴት |
|------|--------|
| ቋንቋ | Go 1.27+ with CGO |
| የjq ሞተር | libjq 1.8.1 |
| የግቤት ቅርጸቶች | JSON, TOML, YAML, CSV |
| የውጤት ቅርጸቶች | JSON (ነባሪ), TOML, YAML, CSV |
| ፈቃድ | MIT |
| ማከማቻ | https://github.com/raidkon-world/tq |

## ሌሎች ቋንቋዎች

ለሁሉም ትርጉሞች [የሰነድ ማውጫ](../README.md) ይመልከቱ።
