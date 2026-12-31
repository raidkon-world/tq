# توثيق tq

`tq` معالج سطر أوامر على طريقة [`jq`](https://jqlang.org/). بيطبّق فلتر **jq 1.8.1** على إدخال منظّم وبيكتب النتيجة على الخرج القياسي.

على عكس `jq`، `tq` يقدر يقرا **JSON وTOML وYAML وCSV**. لغة الفلاتر والخيارات وأكواد الخروج ماشية مع jq 1.8.1. المحرّك هو مكتبة `libjq` الحقيقية، علشان كده الموديولات و`inputs` و`halt_error` و`--stream` وباقي مميزات jq بتشتغل زي ما في `jq`.

## المحتويات

1. [التثبيت](installation.md)
2. [الاستخدام](usage.md)
3. [مرجع سطر الأوامر](cli.md)
4. [التطوير والاختبارات والإصدارات](development.md)

## tq بيعمل إيه

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- الإدخال الافتراضي JSON، زي `jq`.
- الملفات اللي بتنتهي بـ `.toml` أو `.yaml` أو `.yml` أو `.csv` بتتعرف لوحدها.
- الخرج الافتراضي JSON. خرج YAML وTOML وCSV متاح بالخيارات.
- دخل JSON بيقبل تعليقات JSONC (`//` و`/* */`). خرج JSONC/TOML/YAML بنفس الصيغة بيحافظ على التعليقات. `-i` بيعدّل الملفات في مكانها.
- لغة الفلاتر هي jq. شوف [دليل jq](https://jqlang.org/manual/) للغة نفسها.

## أمثلة سريعة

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

## معلومات المشروع

| البند | القيمة |
|------|--------|
| اللغة | Go 1.27+ with CGO |
| محرّك jq | libjq 1.8.1 |
| صيغ الإدخال | JSON, TOML, YAML, CSV |
| صيغ الخرج | JSON (افتراضي), TOML, YAML, CSV |
| الرخصة | MIT |
| المستودع | https://github.com/raidkon-world/tq |

## لغات تانية

شوف [فهرس التوثيق](../README.md) لكل الترجمات.
