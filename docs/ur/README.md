# tq دستاویزات

`tq` [`jq`](https://jqlang.org/) کے انداز کا کمانڈ لائن پروسیسر ہے۔ یہ ساختہ ان پٹ پر **jq 1.8.1** فلٹر لگاتا ہے اور نتیجہ معیاری آؤٹ پٹ پر لکھتا ہے۔

`jq` کے برعکس `tq` **JSON، TOML، YAML اور CSV** پڑھ سکتا ہے۔ فلٹر زبان، جھنڈے اور اخراج کوڈ jq 1.8.1 کی پیروی کرتے ہیں۔ انجن اصل `libjq` لائبریری ہے، اس لیے ماڈیول، `inputs`، `halt_error`، `--stream` اور دیگر jq خصوصیات `jq` کی طرح کام کرتی ہیں۔

## فہرست

1. [تنصیب](installation.md)
2. [استعمال](usage.md)
3. [کمانڈ لائن حوالہ](cli.md)
4. [ترقی، ٹیسٹ اور ریلیز](development.md)

## tq کیا کرتا ہے

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- طے شدہ ان پٹ JSON ہے، `jq` کی طرح۔
- `.toml`، `.yaml`، `.yml` یا `.csv` پر ختم ہونے والی فائلیں خود بخود پہچانی جاتی ہیں۔
- JSON ان پٹ JSONC تبصرے (`//` اور `/* */`) قبول کرتا ہے۔ اسی فارمیٹ کا JSONC/TOML/YAML آؤٹ پٹ تبصرے رکھتا ہے۔ `-i` فائلوں کو موقع پر ترمیم کرتا ہے۔
- طے شدہ آؤٹ پٹ JSON ہے۔ YAML، TOML اور CSV آؤٹ پٹ جھنڈوں سے دستیاب ہے۔
- فلٹر زبان jq ہے۔ خود زبان کے لیے [jq دستی](https://jqlang.org/manual/) دیکھیں۔

## فوری مثالیں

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

## منصوبے کی معلومات

| شے | قدر |
|------|--------|
| زبان | Go 1.27+ with CGO |
| jq انجن | libjq 1.8.1 |
| ان پٹ فارمیٹس | JSON, TOML, YAML, CSV |
| آؤٹ پٹ فارمیٹس | JSON (طے شدہ), TOML, YAML, CSV |
| لائسنس | MIT |
| ذخیرہ | https://github.com/raidkon-world/tq |

## دیگر زبانیں

تمام تراجم کے لیے [دستاویزات کی فہرست](../README.md) دیکھیں۔
