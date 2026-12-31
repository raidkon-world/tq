# استعمال

## خلاصہ

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

اگر فلٹر نہ دیا جائے اور معیاری ان پٹ ٹرمینل نہ ہو تو `tq` `.` استعمال کرتا ہے۔

## JSON، طے شدہ فارمیٹ

`tq` JSON اقدار کا سلسلہ پڑھتا ہے، `jq` کی طرح:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON تجزیہ jq پارسر استعمال کرتا ہے، بشمول `NaN` اور `Infinity` جیسی jq توسیعات (IEEE اعداد میں تبدیل ہونے کے بعد دونوں `null` بن جاتے ہیں، jq کے مطابق)۔

JSON ان پٹ میں JSONC تبصرے (`//` اور `/* */`) بھی ہو سکتے ہیں۔ `"http://example.com"` جیسی سٹرنگیں نہیں بدلتیں۔ جب JSON آؤٹ پٹ اصل دستاویز رکھتا ہے تو وہ تبصرے محفوظ رہتے ہیں:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML اور CSV

جب فائل کا نام `.toml`، `.yaml`، `.yml` یا `.csv` پر ختم ہو تو `tq` وہ فارمیٹ خود منتخب کرتا ہے:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

معیاری ان پٹ کے لیے فارمیٹ واضح طور پر سیٹ کریں:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

یا `--input-format json|toml|yaml|csv|auto` استعمال کریں۔

### CSV قواعد

- طے شدہ طور پر پہلی قطار سرخی سمجھی جاتی ہے۔ ہر اگلی قطار ایک آبجیکٹ بنتی ہے۔
- `--csv-no-header` CSV کو صفوں کی صف کے طور پر پڑھتا ہے۔
- CSV خانے سٹرنگ ہیں۔ انہیں فلٹر میں تبدیل کریں، مثلاً `tonumber`۔

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML اور TOML اقدار

- YAML دستاویزات jq ڈیٹا ماڈل میں تبدیل ہوتی ہیں۔ متعدد YAML دستاویزات متعدد jq ان پٹ بنتی ہیں۔
- TOML جدول آبجیکٹ بنتے ہیں۔ TOML تاریخ وقت RFC 3339 سٹرنگ بنتے ہیں۔
- جب آؤٹ پٹ اسی TOML یا YAML فارمیٹ میں رہتا ہے تو `tq` اصل دستاویز دوبارہ لکھتا ہے اور تبصرے رکھتا ہے۔

## آؤٹ پٹ فارمیٹس

طے شدہ آؤٹ پٹ خوبصورت JSON ہے جب تک `-c` سیٹ نہ ہو۔

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML آؤٹ پٹ کے لیے ہر نتیجہ آبجیکٹ ہونا چاہیے۔
- CSV آؤٹ پٹ کے لیے ہر نتیجہ صف ہونا چاہیے۔ آبجیکٹس کی صفیں سرخی قطار لکھتی ہیں جب تک `--csv-no-header` سیٹ نہ ہو۔
- اسی فارمیٹ کا TOML اور YAML آؤٹ پٹ ان پٹ دستاویز کے تبصرے رکھتا ہے۔
- JSON کو JSON کے طور پر دوبارہ لکھنے پر JSONC تبصرے رہتے ہیں۔ `-c` اب بھی تبصروں کے بغیر مختصر JSON لکھتا ہے۔

## موقع پر ترمیم

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` ہر فائل کو عارضی فائل کے ذریعے لکھتا ہے پھر اصل کو بدل دیتا ہے۔ اگر فلٹر ناکام ہو تو اصل فائل نہیں بدلتی۔ `-i` کے ساتھ طے شدہ آؤٹ پٹ فارمیٹ فائل فارمیٹ کی پیروی کرتا ہے، اس لیے `.json` فائل JSON رہتی ہے اور `.toml` فائل TOML رہتی ہے۔

## فلٹرز

فلٹر ایک jq پروگرام ہے۔ عام نمونے:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

فلٹر کو اقتباس میں رکھیں تاکہ شیل `|`، `*` یا خالی جگہیں نہ پھیلائے۔

## فائلیں اور معیاری ان پٹ

```bash
tq -c . a.json b.json
tq -c . *.toml
```

اگر کوئی فائل نہ دی جائے تو `tq` معیاری ان پٹ پڑھتا ہے۔

## خام متن

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## اخراج کی حالت

| کوڈ | مطلب |
|------|---------|
| 0 | کامیابی |
| 1 | `-e` اور آخری آؤٹ پٹ `false` یا `null` تھا |
| 2 | استعمال یا نظام کی خرابی |
| 3 | فلٹر کمپائل کی خرابی |
| 4 | `-e` اور کوئی آؤٹ پٹ پیدا نہیں ہوا |
| 5 | تجزیہ یا رن ٹائم خرابی |

`halt` اور `halt_error` jq جیسے ہی کوڈ استعمال کرتے ہیں۔
