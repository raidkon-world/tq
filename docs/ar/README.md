# توثيق tq

`tq` معالج سطر أوامر على نمط [`jq`](https://jqlang.org/). يطبّق مرشّح **jq 1.8.1** على إدخال منظّم ويكتب النتيجة إلى الخرج القياسي.

بخلاف `jq`، يستطيع `tq` قراءة **JSON وTOML وYAML وCSV**. لغة المرشّحات والخيارات ورموز الخروج تتبع jq 1.8.1. المحرّك هو مكتبة `libjq` الحقيقية، لذلك تعمل الوحدات و`inputs` و`halt_error` و`--stream` وميزات jq الأخرى كما في `jq`.

## المحتويات

1. [التثبيت](installation.md)
2. [الاستخدام](usage.md)
3. [مرجع سطر الأوامر](cli.md)
4. [التطوير والاختبارات والإصدارات](development.md)

## ماذا يفعل tq

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- الإدخال الافتراضي هو JSON، كما في `jq`.
- تُكتشف الملفات المنتهية بـ `.toml` أو `.yaml` أو `.yml` أو `.csv` تلقائياً.
- الخرج الافتراضي هو JSON. يتوفر خرج YAML وTOML وCSV عبر الخيارات.
- يقبل دخل JSON تعليقات JSONC (`//` و`/* */`). خرج JSONC/TOML/YAML بنفس الصيغة يحافظ على التعليقات. يعدّل `-i` الملفات في مكانها.
- لغة المرشّحات هي jq. راجع [دليل jq](https://jqlang.org/manual/) للغة نفسها.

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

## حقائق المشروع

| البند | القيمة |
|------|--------|
| اللغة | Go 1.27+ with CGO |
| محرّك jq | libjq 1.8.1 |
| صيغ الإدخال | JSON, TOML, YAML, CSV |
| صيغ الخرج | JSON (افتراضي), TOML, YAML, CSV |
| الرخصة | MIT |
| المستودع | https://github.com/raidkon-world/tq |

## لغات أخرى

راجع [فهرس التوثيق](../README.md) لجميع الترجمات.
