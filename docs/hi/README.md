# tq दस्तावेज़

`tq` [`jq`](https://jqlang.org/) जैसी शैली का कमांड-लाइन प्रोसेसर है। यह संरचित इनपुट पर **jq 1.8.1** फ़िल्टर लागू करता है और परिणाम मानक आउटपुट पर लिखता है।

`jq` से अलग, `tq` **JSON, TOML, YAML और CSV** पढ़ सकता है। फ़िल्टर भाषा, फ़्लैग और निकास कोड jq 1.8.1 का अनुसरण करते हैं। इंजन वास्तविक `libjq` लाइब्रेरी है, इसलिए मॉड्यूल, `inputs`, `halt_error`, `--stream` और अन्य jq सुविधाएँ `jq` जैसी ही काम करती हैं।

## विषय सूची

1. [स्थापना](installation.md)
2. [उपयोग](usage.md)
3. [कमांड-लाइन संदर्भ](cli.md)
4. [विकास, परीक्षण और रिलीज़](development.md)

## tq क्या करता है

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- डिफ़ॉल्ट इनपुट JSON है, `jq` के समान।
- `.toml`, `.yaml`, `.yml` या `.csv` पर समाप्त फ़ाइलें स्वतः पहचानी जाती हैं।
- डिफ़ॉल्ट आउटपुट JSON है। YAML, TOML और CSV आउटपुट फ़्लैग से उपलब्ध हैं।
- JSON इनपुट JSONC टिप्पणियाँ (`//` और `/* */`) स्वीकार करता है। समान प्रारूप वाला JSONC/TOML/YAML आउटपुट टिप्पणियाँ रखता है। `-i` फ़ाइलों को यथास्थान संपादित करता है।
- फ़िल्टर भाषा jq है। भाषा के लिए [jq मैनुअल](https://jqlang.org/manual/) देखें।

## त्वरित उदाहरण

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

## परियोजना तथ्य

| मद | मान |
|------|--------|
| भाषा | Go 1.27+ with CGO |
| jq इंजन | libjq 1.8.1 |
| इनपुट प्रारूप | JSON, TOML, YAML, CSV |
| आउटपुट प्रारूप | JSON (डिफ़ॉल्ट), TOML, YAML, CSV |
| लाइसेंस | MIT |
| रिपॉज़िटरी | https://github.com/raidkon-world/tq |

## अन्य भाषाएँ

सभी अनुवाद [दस्तावेज़ सूची](../README.md) में हैं।
