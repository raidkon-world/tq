# tq دستاویزات

`tq` [`jq`](https://jqlang.org/) دے انداز دا کمانڈ لائن پروسیسر اے۔ ایہ ساختہ ان پٹ تے **jq 1.8.1** فلٹر لاؤندا اے تے نتیجہ معیاری آؤٹ پٹ تے لکھدا اے۔

`jq` توں وکھرا، `tq` **JSON، TOML، YAML تے CSV** پڑھ سکدا اے۔ فلٹر زبان، جھنڈے تے اخراج کوڈ jq 1.8.1 دی پیروی کردے نیں۔ انجن اصل `libjq` لائبریری اے، ایس لئی ماڈیول، `inputs`، `halt_error`، `--stream` تے ہور jq خصوصیات `jq` وانگ کم کردیاں نیں۔

## فہرست

1. [تنصیب](installation.md)
2. [استعمال](usage.md)
3. [کمانڈ لائن حوالہ](cli.md)
4. [ترقی، ٹیسٹ اور ریلیز](development.md)

## tq کی کردا اے

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- طے شدہ ان پٹ JSON اے، `jq` وانگ۔
- `.toml`، `.yaml`، `.yml` یا `.csv` تے ختم ہون والیاں فائلاں آپے پہچانیاں جاندیاں نیں۔
- طے شدہ آؤٹ پٹ JSON اے۔ YAML، TOML تے CSV آؤٹ پٹ جھنڈیاں نال ملدا اے۔
- JSON ان پٹ JSONC تبصرے (`//` تے `/* */`) قبول کردا اے۔ اوہی فارمیٹ دا JSONC/TOML/YAML آؤٹ پٹ تبصرے رکھدا اے۔ `-i` فائلاں نوں تھاں تے ترمیم کردا اے۔
- فلٹر زبان jq اے۔ زبان لئی [jq دستی](https://jqlang.org/manual/) ویکھو۔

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

ساریاں ترجمیاں لئی [دستاویزات دی فہرست](../README.md) ویکھو۔
