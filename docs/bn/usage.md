# ব্যবহার

## সারাংশ

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

ফিল্টার না দিলে এবং স্ট্যান্ডার্ড ইনপুট টার্মিনাল না হলে `tq` `.` ব্যবহার করে।

## JSON, ডিফল্ট ফরম্যাট

`tq` JSON মানের প্রবাহ পড়ে, `jq`-এর মতো:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON পার্সিং jq পার্সার ব্যবহার করে, `NaN` ও `Infinity`-এর মতো jq সম্প্রসারণসহ (IEEE সংখ্যায় রূপান্তরের পর দুটোই `null` হয়, jq-এর মতো)।

JSON ইনপুটে JSONC মন্তব্যও (`//` ও `/* */`) থাকতে পারে। `"http://example.com"`-এর মতো স্ট্রিং অপরিবর্তিত থাকে। JSON আউটপুট মূল নথি রাখলে সেই মন্তব্য সংরক্ষিত হয়:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML এবং CSV

ফাইলের নাম `.toml`, `.yaml`, `.yml` বা `.csv` দিয়ে শেষ হলে `tq` সেই ফরম্যাট স্বয়ংক্রিয়ভাবে বেছে নেয়:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

স্ট্যান্ডার্ড ইনপুটের জন্য ফরম্যাট স্পষ্টভাবে সেট করুন:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

অথবা `--input-format json|toml|yaml|csv|auto` ব্যবহার করুন।

### CSV নিয়ম

- ডিফল্টভাবে প্রথম সারি শিরোনাম ধরা হয়। পরের প্রতিটি সারি একটি অবজেক্ট হয়।
- `--csv-no-header` CSV কে অ্যারের অ্যারে হিসেবে পড়ে।
- CSV ক্ষেত্র স্ট্রিং। ফিল্টারে সেগুলো রূপান্তর করুন, যেমন `tonumber`।

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML ও TOML মান

- YAML নথি jq ডেটা মডেলে রূপান্তরিত হয়। একাধিক YAML নথি একাধিক jq ইনপুট হয়।
- TOML টেবিল অবজেক্ট হয়। TOML তারিখ-সময় RFC 3339 স্ট্রিং হয়।
- আউটপুট একই TOML বা YAML ফরম্যাটে থাকলে `tq` মূল নথি পুনর্লিখন করে এবং মন্তব্য রাখে।

## আউটপুট ফরম্যাট

ডিফল্ট আউটপুট সুন্দরভাবে মুদ্রিত JSON, যদি `-c` সেট না থাকে।

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML আউটপুটের জন্য প্রতিটি ফল অবজেক্ট হতে হবে।
- CSV আউটপুটের জন্য প্রতিটি ফল অ্যারে হতে হবে। অবজেক্টের অ্যারে শিরোনাম সারি লেখে যদি `--csv-no-header` সেট না থাকে।
- একই ফরম্যাটের TOML ও YAML আউটপুট ইনপুট নথির মন্তব্য রাখে।
- JSON কে JSON হিসেবে পুনর্লিখন করলে JSONC মন্তব্য থাকে। `-c` এখনও মন্তব্য ছাড়া কমপ্যাক্ট JSON লেখে।

## জায়গায় সম্পাদনা

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` প্রতিটি ফাইল অস্থায়ী ফাইলে লেখে তারপর মূলটি প্রতিস্থাপন করে। ফিল্টার ব্যর্থ হলে মূল ফাইল অপরিবর্তিত থাকে। `-i` দিলে ডিফল্ট আউটপুট ফরম্যাট ফাইলের ফরম্যাট অনুসরণ করে, তাই `.json` ফাইল JSON থাকে এবং `.toml` ফাইল TOML থাকে।

## ফিল্টার

ফিল্টার একটি jq প্রোগ্রাম। সাধারণ ধরন:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

ফিল্টার উদ্ধৃতিতে রাখুন যাতে শেল `|`, `*` বা ফাঁকা স্থান প্রসারিত না করে।

## ফাইল ও স্ট্যান্ডার্ড ইনপুট

```bash
tq -c . a.json b.json
tq -c . *.toml
```

কোনো ফাইল না দিলে `tq` স্ট্যান্ডার্ড ইনপুট পড়ে।

## কাঁচা পাঠ্য

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## এক্সিট স্ট্যাটাস

| কোড | অর্থ |
|------|---------|
| 0 | সফল |
| 1 | `-e` এবং শেষ আউটপুট ছিল `false` বা `null` |
| 2 | ব্যবহার বা সিস্টেম ত্রুটি |
| 3 | ফিল্টার কম্পাইল ত্রুটি |
| 4 | `-e` এবং কোনো আউটপুট তৈরি হয়নি |
| 5 | পার্স বা রানটাইম ত্রুটি |

`halt` ও `halt_error` jq-এর মতোই কোড ব্যবহার করে।
