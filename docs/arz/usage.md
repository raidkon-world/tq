# الاستخدام

## الصيغة

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

لو مفيش فلتر والدخل القياسي مش طرفية، `tq` بيستخدم `.`.

## JSON هو الصيغة الافتراضية

`tq` بيقرا تدفق قيم JSON زي `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

تحليل JSON بيستخدم محلّل jq، بما فيه امتدادات jq زي `NaN` و`Infinity` (الاتنين بيبقوا `null` بعد التحويل لأعداد IEEE، زي jq).

## TOML, YAML و CSV

لما اسم الملف ينتهي بـ `.toml` أو `.yaml` أو `.yml` أو `.csv`، `tq` بيختار الصيغة دي لوحده:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

للدخل القياسي، حدّد الصيغة بشكل صريح:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

أو استخدم `--input-format json|toml|yaml|csv|auto`.

### قواعد CSV

- افتراضياً الصف الأول بيتعامل كترويسة. كل صف بعده بيبقى كائن.
- `--csv-no-header` بيقرا CSV كمصفوفة من المصفوفات.
- حقول CSV سلاسل. حوّلها في الفلتر، مثلاً بـ `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### قيم YAML وTOML

- مستندات YAML بتتحوّل لنموذج بيانات jq. أكتر من مستند YAML بيبقوا أكتر من دخل jq.
- جداول TOML بتبقى كائنات. تواريخ وأوقات TOML بتبقى سلاسل RFC 3339.
- ترتيب مفاتيح الكائنات من TOML/YAML مش مضمون بعد التحويل.

## صيغ الخرج

الخرج الافتراضي JSON منسّق إلا لو `-c` متظبط.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- خرج TOML محتاج كل نتيجة تكون كائن.
- خرج CSV محتاج كل نتيجة تكون مصفوفة. مصفوفات الكائنات بتكتب صف ترويسة إلا لو `--csv-no-header` متظبط.

## المرشّحات

الفلتر برنامج jq. أنماط شائعة:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

حط الفلتر بين علامات تنصيص علشان الشل ما يوسّعش `|` أو `*` أو المسافات.

## الملفات والدخل القياسي

```bash
tq -c . a.json b.json
tq -c . *.toml
```

لو مفيش ملفات، `tq` بيقرا الدخل القياسي.

## نص خام

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## حالة الخروج

| الرمز | المعنى |
|------|---------|
| 0 | نجاح |
| 1 | `-e` وآخر خرج كان `false` أو `null` |
| 2 | خطأ استخدام أو نظام |
| 3 | خطأ ترجمة الفلتر |
| 4 | `-e` وماطلعش أي خرج |
| 5 | خطأ تحليل أو تشغيل |

`halt` و`halt_error` بيستخدموا نفس أكواد jq.
