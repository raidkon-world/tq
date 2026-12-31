# کاربرد

## خلاصه

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

اگر فیلتری داده نشود و ورودی استاندارد پایانه نباشد، `tq` از `.` استفاده می‌کند.

## JSON، قالب پیش‌فرض

`tq` جریانی از مقادیر JSON را مانند `jq` می‌خواند:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

تجزیهٔ JSON از تجزیه‌گر jq استفاده می‌کند، از جمله گسترش‌های jq مانند `NaN` و `Infinity` (هر دو پس از تبدیل به اعداد IEEE به `null` تبدیل می‌شوند، مطابق jq).

ورودی JSON می‌تواند نظرهای JSONC (`//` و `/* */`) هم داشته باشد. رشته‌هایی مانند `"http://example.com"` تغییر نمی‌کنند. وقتی خروجی JSON سند اصلی را نگه دارد، آن نظرها حفظ می‌شوند:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML و CSV

وقتی نام پرونده به `.toml`، `.yaml`، `.yml` یا `.csv` ختم شود، `tq` آن قالب را خودکار برمی‌گزیند:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

برای ورودی استاندارد، قالب را صریحاً تنظیم کنید:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

یا از `--input-format json|toml|yaml|csv|auto` استفاده کنید.

### قواعد CSV

- به‌طور پیش‌فرض ردیف نخست سرآیند در نظر گرفته می‌شود. هر ردیف بعدی یک شیء می‌شود.
- `--csv-no-header` فایل CSV را به‌صورت آرایه‌ای از آرایه‌ها می‌خواند.
- فیلدهای CSV رشته هستند. آن‌ها را در فیلتر تبدیل کنید، مثلاً با `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### مقادیر YAML و TOML

- اسناد YAML به مدل دادهٔ jq تبدیل می‌شوند. چند سند YAML به چند ورودی jq تبدیل می‌شود.
- جدول‌های TOML به شیء تبدیل می‌شوند. تاریخ‌زمان TOML به رشته‌های RFC 3339 تبدیل می‌شود.
- وقتی خروجی در همان قالب TOML یا YAML بماند، `tq` سند اصلی را بازنویسی می‌کند و نظرها را نگه می‌دارد.

## قالب‌های خروجی

خروجی پیش‌فرض JSON قالب‌بندی‌شده است مگر اینکه `-c` تنظیم شده باشد.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- خروجی TOML نیازمند آن است که هر نتیجه یک شیء باشد.
- خروجی CSV نیازمند آن است که هر نتیجه یک آرایه باشد. آرایه‌های اشیاء یک ردیف سرآیند می‌نویسند مگر اینکه `--csv-no-header` تنظیم شده باشد.
- خروجی TOML و YAML با همان قالب نظرهای سند ورودی را نگه می‌دارد.
- نظرهای JSONC وقتی JSON به‌صورت JSON بازنویسی شود حفظ می‌شوند. `-c` همچنان JSON فشرده بدون نظر می‌نویسد.

## ویرایش درجا

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` هر پرونده را از طریق یک پروندهٔ موقت می‌نویسد و سپس اصل را جایگزین می‌کند. اگر فیلتر شکست بخورد پروندهٔ اصلی بدون تغییر می‌ماند. با `-i` قالب خروجی پیش‌فرض از قالب پرونده پیروی می‌کند، بنابراین پروندهٔ `.json` به صورت JSON می‌ماند و پروندهٔ `.toml` به صورت TOML می‌ماند.

## فیلترها

فیلتر یک برنامهٔ jq است. الگوهای رایج:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

فیلتر را نقل‌قول کنید تا پوسته `|`، `*` یا فاصله‌ها را گسترش ندهد.

## پرونده‌ها و ورودی استاندارد

```bash
tq -c . a.json b.json
tq -c . *.toml
```

اگر پرونده‌ای داده نشود، `tq` ورودی استاندارد را می‌خواند.

## متن خام

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## وضعیت خروج

| کد | معنا |
|------|---------|
| 0 | موفقیت |
| 1 | `-e` و آخرین خروجی `false` یا `null` بود |
| 2 | خطای کاربرد یا سامانه |
| 3 | خطای کامپایل فیلتر |
| 4 | `-e` و هیچ خروجی تولید نشد |
| 5 | خطای تجزیه یا زمان اجرا |

`halt` و `halt_error` همان کدهای jq را به کار می‌برند.
