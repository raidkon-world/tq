# مستندات tq

`tq` یک پردازشگر خط فرمان به سبک [`jq`](https://jqlang.org/) است. یک فیلتر **jq 1.8.1** را روی ورودی ساخت‌یافته اعمال می‌کند و نتیجه را در خروجی استاندارد می‌نویسد.

برخلاف `jq`، برنامهٔ `tq` می‌تواند **JSON، TOML، YAML و CSV** را بخواند. زبان فیلتر، پرچم‌ها و کدهای خروج از jq 1.8.1 پیروی می‌کنند. موتور همان کتابخانهٔ واقعی `libjq` است، بنابراین ماژول‌ها، `inputs`، `halt_error`، `--stream` و دیگر قابلیت‌های jq مانند `jq` رفتار می‌کنند.

## فهرست

1. [نصب](installation.md)
2. [کاربرد](usage.md)
3. [مرجع خط فرمان](cli.md)
4. [توسعه، آزمون‌ها و انتشارها](development.md)

## tq چه می‌کند

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- ورودی پیش‌فرض JSON است، همانند `jq`.
- پرونده‌هایی که به `.toml`، `.yaml`، `.yml` یا `.csv` ختم می‌شوند به‌صورت خودکار تشخیص داده می‌شوند.
- خروجی پیش‌فرض JSON است. خروجی YAML، TOML و CSV با پرچم‌ها در دسترس است.
- ورودی JSON نظرهای JSONC (`//` و `/* */`) را می‌پذیرد. خروجی JSONC/TOML/YAML با همان قالب نظرها را نگه می‌دارد. `-i` پرونده‌ها را درجا ویرایش می‌کند.
- زبان فیلتر jq است. برای خود زبان به [راهنمای jq](https://jqlang.org/manual/) مراجعه کنید.

## نمونه‌های سریع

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

## اطلاعات پروژه

| مورد | مقدار |
|------|--------|
| زبان | Go 1.27+ with CGO |
| موتور jq | libjq 1.8.1 |
| قالب‌های ورودی | JSON, TOML, YAML, CSV |
| قالب‌های خروجی | JSON (پیش‌فرض), TOML, YAML, CSV |
| مجوز | MIT |
| مخزن | https://github.com/raidkon-world/tq |

## زبان‌های دیگر

برای همهٔ ترجمه‌ها [فهرست مستندات](../README.md) را ببینید.
