# tq নথি

`tq` [`jq`](https://jqlang.org/)-এর ধাঁচের একটি কমান্ড-লাইন প্রসেসর। এটি কাঠামোবদ্ধ ইনপুটে **jq 1.8.1** ফিল্টার প্রয়োগ করে এবং ফল স্ট্যান্ডার্ড আউটপুটে লেখে।

`jq` থেকে আলাদাভাবে `tq` **JSON, TOML, YAML ও CSV** পড়তে পারে। ফিল্টার ভাষা, ফ্ল্যাগ ও এক্সিট কোড jq 1.8.1 অনুসরণ করে। ইঞ্জিন আসল `libjq` লাইব্রেরি, তাই মডিউল, `inputs`, `halt_error`, `--stream` ও অন্যান্য jq বৈশিষ্ট্য `jq`-এর মতোই কাজ করে।

## সূচি

1. [ইনস্টলেশন](installation.md)
2. [ব্যবহার](usage.md)
3. [কমান্ড-লাইন রেফারেন্স](cli.md)
4. [উন্নয়ন, পরীক্ষা ও রিলিজ](development.md)

## tq কী করে

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- ডিফল্ট ইনপুট JSON, `jq`-এর মতো।
- `.toml`, `.yaml`, `.yml` বা `.csv` দিয়ে শেষ হওয়া ফাইল স্বয়ংক্রিয়ভাবে শনাক্ত হয়।
- ডিফল্ট আউটপুট JSON। YAML, TOML ও CSV আউটপুট ফ্ল্যাগ দিয়ে পাওয়া যায়।
- JSON ইনপুট JSONC মন্তব্য (`//` ও `/* */`) গ্রহণ করে। একই ফরম্যাটের JSONC/TOML/YAML আউটপুট মন্তব্য রাখে। `-i` ফাইল জায়গায় সম্পাদনা করে।
- ফিল্টার ভাষা jq। ভাষাটির জন্য [jq ম্যানুয়াল](https://jqlang.org/manual/) দেখুন।

## দ্রুত উদাহরণ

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

## প্রকল্পের তথ্য

| বিষয় | মান |
|------|--------|
| ভাষা | Go 1.27+ with CGO |
| jq ইঞ্জিন | libjq 1.8.1 |
| ইনপুট ফরম্যাট | JSON, TOML, YAML, CSV |
| আউটপুট ফরম্যাট | JSON (ডিফল্ট), TOML, YAML, CSV |
| লাইসেন্স | MIT |
| রিপোজিটরি | https://github.com/raidkon-world/tq |

## অন্যান্য ভাষা

সব অনুবাদের জন্য [নথি সূচি](../README.md) দেখুন।
