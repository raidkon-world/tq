# مرجع سطر الأوامر

يطبع `tq --help` قائمة الخيارات الكاملة. الخيارات تطابق jq 1.8.1 إضافة إلى خيارات الصيغ.

## خيارات متوافقة مع jq

| الخيار | الوصف |
|--------|-------------|
| `-n`, `--null-input` | استخدام `null` كقيمة الدخل الوحيدة. |
| `-R`, `--raw-input` | قراءة كل سطر دخل كسلسلة. |
| `-s`, `--slurp` | قراءة كل المدخلات في مصفوفة واحدة. |
| `-c`, `--compact-output` | JSON مضغوط بدل JSON منسّق. |
| `-r`, `--raw-output` | كتابة السلاسل دون علامات اقتباس. |
| `--raw-output0` | مثل `-r`، وإنهاء كل قيمة بـ NUL. |
| `-j`, `--join-output` | مثل `-r`، دون سطر جديد بعد كل قيمة. |
| `-a`, `--ascii-output` | تهريب المحارف غير ASCII. |
| `-S`, `--sort-keys` | فرز مفاتيح الكائنات عند الخرج. |
| `-C`, `--color-output` | تلوين JSON حتى خارج الطرفية. |
| `-M`, `--monochrome-output` | تعطيل اللون. |
| `--tab` | المسافة البادئة بعلامات جدولة. |
| `--indent n` | المسافة البادئة بـ `n` مسافات (`-1` يعني جدولة، والحد الأقصى `7`). |
| `--unbuffered` | تفريغ المخزن بعد كل قيمة خرج. |
| `--stream` | تحليل الدخل بأسلوب التدفق. |
| `--stream-errors` | مثل `--stream`، والإبلاغ عن أخطاء التحليل كمصفوفات. |
| `--seq` | استخدام `application/json-seq` (JSON مفصول بـ RS). |
| `-f`, `--from-file` | قراءة المرشّح من ملف. |
| `-L`, `--library-path dir` | البحث عن الوحدات في الدليل `dir`. |
| `--arg name value` | ربط `$name` بسلسلة. |
| `--argjson name value` | ربط `$name` بقيمة JSON. |
| `--slurpfile name file` | ربط `$name` بمصفوفة قيم JSON من `file`. |
| `--rawfile name file` | ربط `$name` بالمحتوى الخام لـ `file`. |
| `--args` | تصبح الوسائط المتبقية سلاسل `$ARGS.positional`. |
| `--jsonargs` | تصبح الوسائط المتبقية قيم JSON في `$ARGS.positional`. |
| `-e`, `--exit-status` | تعيين رمز الخروج من آخر قيمة خرج. |
| `-b`, `--binary` | مقبول للتوافق مع jq. |
| `-V`, `--version` | طباعة الإصدار. |
| `--build-configuration` | طباعة معلومات البناء. |
| `-h`, `--help` | طباعة المساعدة. |
| `--` | إيقاف تحليل الخيارات. |
| `--run-tests [file]` | تشغيل صيغة مجموعة اختبارات jq. |

الوسائط المسماة متاحة أيضاً كـ `$ARGS.named`. الوسائط الموضعية هي `$ARGS.positional`.

## خيارات صيغ tq

| الخيار | الوصف |
|--------|-------------|
| `--input-format f` | `json` أو `toml` أو `yaml` أو `csv` أو `auto` (افتراضي). |
| `--output-format f` | `json` (افتراضي) أو `toml` أو `yaml` أو `csv`. |
| `--toml-input` | مثل `--input-format toml`. |
| `--yaml-input` | مثل `--input-format yaml`. |
| `--csv-input` | مثل `--input-format csv`. |
| `--toml-output` | مثل `--output-format toml`. |
| `--yaml-output` | مثل `--output-format yaml`. |
| `--csv-output` | مثل `--output-format csv`. |
| `--csv-no-header` | معاملة CSV كمصفوفات بدل الكائنات. |
| `-i`, `--in-place` | إعادة كتابة ملفات الدخل. خرج JSONC/TOML/YAML بنفس الصيغة يحافظ على التعليقات. |

## البيئة

| المتغير | المعنى |
|----------|---------|
| `JQ_COLORS` | مخطط الألوان الذي تستخدمه libjq، بنفس صيغة jq. |
| `NO_COLOR` | إذا ضُبط ولم يكن فارغاً، يعطّل اللون ما لم يُعطَ `-C`. |

## الإصدار

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
