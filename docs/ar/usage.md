# الاستخدام

## الصيغة

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

إذا لم يُعطَ مرشّح ولم يكن الدخل القياسي طرفية، يستخدم `tq` القيمة `.`.

## JSON هو الصيغة الافتراضية

يقرأ `tq` تدفقاً من قيم JSON كما يفعل `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

يستخدم تحليل JSON محلّل jq، بما في ذلك امتدادات jq مثل `NaN` و`Infinity` (يصبح كلاهما `null` بعد التحويل إلى أعداد IEEE، مطابقةً لـ jq).

قد يحتوي دخل JSON أيضاً على تعليقات JSONC (`//` و`/* */`). تبقى السلاسل مثل `"http://example.com"` دون تغيير. عندما يحافظ خرج JSON على المستند الأصلي تُحفظ تلك التعليقات:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML و CSV

عندما ينتهي اسم الملف بـ `.toml` أو `.yaml` أو `.yml` أو `.csv`، يختار `tq` تلك الصيغة تلقائياً:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

للدخل القياسي، عيّن الصيغة صراحة:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

أو استخدم `--input-format json|toml|yaml|csv|auto`.

### قواعد CSV

- افتراضياً تُعامل الصف الأول كترويسة. يصبح كل صف تالٍ كائناً.
- يقرأ `--csv-no-header` ملف CSV كمصفوفة من المصفوفات.
- حقول CSV سلاسل. حوّلها في المرشّح، مثلاً بـ `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### قيم YAML وTOML

- تُحوَّل مستندات YAML إلى نموذج بيانات jq. تصبح مستندات YAML المتعددة مدخلات jq متعددة.
- تصبح جداول TOML كائنات. تصبح تواريخ وأوقات TOML سلاسل RFC 3339.
- عندما يبقى الخرج بصيغة TOML أو YAML نفسها، يعيد `tq` كتابة المستند الأصلي ويحافظ على التعليقات.

## صيغ الخرج

الخرج الافتراضي JSON منسّق ما لم يُضبط `-c`.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- يتطلب خرج TOML أن تكون كل نتيجة كائناً.
- يتطلب خرج CSV أن تكون كل نتيجة مصفوفة. تكتب مصفوفات الكائنات صف ترويسة ما لم يُضبط `--csv-no-header`.
- خرج TOML وYAML بنفس الصيغة يحافظ على تعليقات مستند الدخل.
- تُحفظ تعليقات JSONC عند إعادة كتابة JSON كـ JSON. ما زال `-c` يكتب JSON مضغوطاً بلا تعليقات.

## التحرير في المكان

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` يكتب كل ملف عبر ملف مؤقت ثم يستبدل الأصل. إذا فشل المرشّح يبقى الملف الأصلي دون تغيير. مع `-i` تتبع صيغة الخرج الافتراضية صيغة الملف، فيبقى ملف `.json` بصيغة JSON ويبقى ملف `.toml` بصيغة TOML.

## المرشّحات

المرشّح برنامج jq. أنماط شائعة:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

ضع المرشّح بين علامتي اقتباس حتى لا توسّع الصدفة `|` أو `*` أو المسافات.

## الملفات والدخل القياسي

```bash
tq -c . a.json b.json
tq -c . *.toml
```

إذا لم تُعطَ ملفات، يقرأ `tq` الدخل القياسي.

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
| 1 | `-e` وكان آخر خرج `false` أو `null` |
| 2 | خطأ استخدام أو نظام |
| 3 | خطأ ترجمة المرشّح |
| 4 | `-e` ولم يُنتج أي خرج |
| 5 | خطأ تحليل أو تشغيل |

يستخدم `halt` و`halt_error` الرموز نفسها التي يستخدمها jq.
