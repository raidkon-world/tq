# کمانڈ لائن حوالہ

`tq --help` مکمل اختیارات کی فہرست چھاپتا ہے۔ اختیارات jq 1.8.1 سے ملتے ہیں، ساتھ فارمیٹ جھنڈے۔

## jq سے ہم آہنگ اختیارات

| اختیار | تفصیل |
|--------|-------------|
| `-n`, `--null-input` | واحد ان پٹ قدر کے طور پر `null` استعمال کریں۔ |
| `-R`, `--raw-input` | ہر ان پٹ سطر کو سٹرنگ کے طور پر پڑھیں۔ |
| `-s`, `--slurp` | تمام ان پٹ ایک صف میں پڑھیں۔ |
| `-c`, `--compact-output` | خوبصورت JSON کی بجائے مختصر JSON۔ |
| `-r`, `--raw-output` | سٹرنگز بغیر اقتباس لکھیں۔ |
| `--raw-output0` | `-r` کی طرح، اور ہر قدر NUL سے ختم کریں۔ |
| `-j`, `--join-output` | `-r` کی طرح، ہر قدر کے بعد نئی سطر کے بغیر۔ |
| `-a`, `--ascii-output` | غیر ASCII حروف کو ایسکیپ کریں۔ |
| `-S`, `--sort-keys` | آؤٹ پٹ پر آبجیکٹ کلیدیں ترتیب دیں۔ |
| `-C`, `--color-output` | ٹرمینل نہ ہونے پر بھی JSON رنگین کریں۔ |
| `-M`, `--monochrome-output` | رنگ بند کریں۔ |
| `--tab` | ٹیب سے انڈینٹ کریں۔ |
| `--indent n` | `n` خالی جگہوں سے انڈینٹ کریں (`-1` کا مطلب ٹیب، زیادہ سے زیادہ `7`)۔ |
| `--unbuffered` | ہر آؤٹ پٹ قدر کے بعد فلش کریں۔ |
| `--stream` | ان پٹ کو سلسلہ وار انداز میں تجزیہ کریں۔ |
| `--stream-errors` | `--stream` کی طرح، اور تجزیہ کی خرابیاں صف کے طور پر بتائیں۔ |
| `--seq` | `application/json-seq` استعمال کریں (RS سے جدا JSON)۔ |
| `-f`, `--from-file` | فلٹر فائل سے پڑھیں۔ |
| `-L`, `--library-path dir` | `dir` ڈائریکٹری میں ماڈیول تلاش کریں۔ |
| `--arg name value` | `$name` کو سٹرنگ سے باندھیں۔ |
| `--argjson name value` | `$name` کو JSON قدر سے باندھیں۔ |
| `--slurpfile name file` | `$name` کو `file` سے JSON اقدار کی صف سے باندھیں۔ |
| `--rawfile name file` | `$name` کو `file` کے خام مواد سے باندھیں۔ |
| `--args` | باقی دلائل `$ARGS.positional` سٹرنگ بنتے ہیں۔ |
| `--jsonargs` | باقی دلائل `$ARGS.positional` JSON اقدار بنتے ہیں۔ |
| `-e`, `--exit-status` | آخری آؤٹ پٹ قدر سے اخراج کوڈ سیٹ کریں۔ |
| `-b`, `--binary` | jq ہم آہنگی کے لیے قبول۔ |
| `-V`, `--version` | ورژن چھاپیں۔ |
| `--build-configuration` | تعمیر کی معلومات چھاپیں۔ |
| `-h`, `--help` | مدد چھاپیں۔ |
| `--` | اختیارات کا تجزیہ روکیں۔ |
| `--run-tests [file]` | jq ٹیسٹ سوٹ فارمیٹ چلائیں۔ |

نامزد دلائل `$ARGS.named` کے طور پر بھی دستیاب ہیں۔ مقامی دلائل `$ARGS.positional` ہیں۔

## tq فارمیٹ اختیارات

| اختیار | تفصیل |
|--------|-------------|
| `--input-format f` | `json`، `toml`، `yaml`، `csv`، یا `auto` (طے شدہ)۔ |
| `--output-format f` | `json` (طے شدہ)، `toml`، `yaml`، یا `csv`۔ |
| `--toml-input` | وہی جیسا `--input-format toml`. |
| `--yaml-input` | وہی جیسا `--input-format yaml`. |
| `--csv-input` | وہی جیسا `--input-format csv`. |
| `--toml-output` | وہی جیسا `--output-format toml`. |
| `--yaml-output` | وہی جیسا `--output-format yaml`. |
| `--csv-output` | وہی جیسا `--output-format csv`. |
| `--csv-no-header` | CSV کو آبجیکٹ کی بجائے صف سمجھیں۔ |
| `-i`, `--in-place` | ان پٹ فائلیں دوبارہ لکھتا ہے۔ اسی فارمیٹ کا JSONC/TOML/YAML آؤٹ پٹ تبصرے رکھتا ہے۔ |

## ماحول

| متغیر | مطلب |
|----------|---------|
| `JQ_COLORS` | libjq کا رنگ سکیم، jq جیسا فارمیٹ۔ |
| `NO_COLOR` | اگر سیٹ ہو اور خالی نہ ہو تو `-C` کے بغیر رنگ بند کرتا ہے۔ |

## ورژن

```bash
tq --version
# tq-0.0.3 (jq-1.8.1)
```
