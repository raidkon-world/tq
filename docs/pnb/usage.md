# استعمال

## خلاصہ

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

جے فلٹر نہ دتا جاوے تے معیاری ان پٹ ٹرمینل نہ ہووے تے `tq` `.` ورتدا اے۔

## JSON، طے شدہ فارمیٹ

`tq` JSON قدراں دا سلسلہ پڑھدا اے، `jq` وانگ:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON تجزیہ jq پارسر استعمال کرتا ہے، بشمول `NaN` اور `Infinity` جیسی jq توسیعات (IEEE اعداد میں تبدیل ہونے کے بعد دونوں `null` بن جاتے ہیں، jq کے مطابق)۔

## TOML, YAML اور CSV

جد فائل دا ناں `.toml`، `.yaml`، `.yml` یا `.csv` تے ختم ہووے تے `tq` اوہ فارمیٹ آپ چُݨدا اے:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

معیاری ان پٹ لئی فارمیٹ صاف طور تے سیٹ کرو:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

یا `--input-format json|toml|yaml|csv|auto` استعمال کریں۔

### CSV قواعد

- طے شدہ طور تے پہلی قطار سرخی سمجھی جاندی اے۔ ہر اگلی قطار اک آبجیکٹ بندی اے۔
- `--csv-no-header` CSV نوں صفاں دی صف وانگ پڑھدا اے۔
- CSV خانے سٹرنگ نیں۔ اوہناں نوں فلٹر وچ بدلو، مثلاً `tonumber`۔

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML اور TOML اقدار

- YAML دستاویزات jq ڈیٹا ماڈل وچ بدل جاندیاں نیں۔ کئی YAML دستاویزات کئی jq ان پٹ بندیاں نیں۔
- TOML جدول آبجیکٹ بندے نیں۔ TOML تاریخ وقت RFC 3339 سٹرنگ بندے نیں۔
- تبدیلی توں بعد TOML/YAML آبجیکٹ کلیدیاں دی ترتیب دی ضمانت نہیں۔

## آؤٹ پٹ فارمیٹس

طے شدہ آؤٹ پٹ سوہݨا JSON اے جد تک `-c` سیٹ نہ ہووے۔

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML آؤٹ پٹ لئی ہر نتیجہ آبجیکٹ ہونا چاہیدا اے۔
- CSV آؤٹ پٹ لئی ہر نتیجہ صف ہونا چاہیدا اے۔ آبجیکٹاں دیاں صفاں سرخی قطار لکھدیاں نیں جد تک `--csv-no-header` سیٹ نہ ہووے۔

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

فلٹر نوں اقتباس وچ رکھو تاں جو شیل `|`، `*` یا خالی تھاں نہ پھیلائے۔

## فائلیں اور معیاری ان پٹ

```bash
tq -c . a.json b.json
tq -c . *.toml
```

جے کوئی فائل نہ دتی جاوے تے `tq` معیاری ان پٹ پڑھدا اے۔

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
| 1 | `-e` تے آخری آؤٹ پٹ `false` یا `null` سی |
| 2 | استعمال یا نظام کی خرابی |
| 3 | فلٹر کمپائل کی خرابی |
| 4 | `-e` تے کوئی آؤٹ پٹ نہیں بنیا |
| 5 | تجزیہ یا رن ٹائم خرابی |

`halt` تے `halt_error` jq وانگ ای کوڈ ورتدے نیں۔
