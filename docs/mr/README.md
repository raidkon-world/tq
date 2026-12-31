# tq दस्तऐवज

`tq` [`jq`](https://jqlang.org/) च्या शैलीतील कमांड-लाइन प्रोसेसर आहे. तो संरचित इनपुटवर **jq 1.8.1** फिल्टर लागू करतो आणि निकाल मानक आउटपुटवर लिहितो.

`jq` पेक्षा वेगळे, `tq` **JSON, TOML, YAML आणि CSV** वाचू शकतो. फिल्टर भाषा, फ्लॅग आणि एक्झिट कोड jq 1.8.1 चे अनुसरण करतात. इंजिन खरे `libjq` ग्रंथालय आहे, म्हणून मॉड्यूल, `inputs`, `halt_error`, `--stream` आणि इतर jq वैशिष्ट्ये `jq` प्रमाणेच काम करतात.

## अनुक्रमणिका

1. [स्थापना](installation.md)
2. [वापर](usage.md)
3. [कमांड-लाइन संदर्भ](cli.md)
4. [विकास, चाचण्या आणि रिलीझ](development.md)

## tq काय करते

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- डीफॉल्ट इनपुट JSON आहे, `jq` प्रमाणे.
- `.toml`, `.yaml`, `.yml` किंवा `.csv` ने संपणाऱ्या फाइल्स आपोआप ओळखल्या जातात.
- डीफॉल्ट आउटपुट JSON आहे. YAML, TOML आणि CSV आउटपुट फ्लॅगद्वारे उपलब्ध आहे.
- JSON इनपुट JSONC टिप्पण्या (`//` आणि `/* */`) स्वीकारतो. समान स्वरूपाचे JSONC/TOML/YAML आउटपुट टिप्पण्या ठेवते. `-i` फाइल्स जागेवर संपादित करतो.
- फिल्टर भाषा jq आहे. भाषेसाठी [jq मॅन्युअल](https://jqlang.org/manual/) पहा.

## जलद उदाहरणे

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

## प्रकल्प माहिती

| बाब | मूल्य |
|------|--------|
| भाषा | Go 1.27+ with CGO |
| jq इंजिन | libjq 1.8.1 |
| इनपुट स्वरूपे | JSON, TOML, YAML, CSV |
| आउटपुट स्वरूपे | JSON (डीफॉल्ट), TOML, YAML, CSV |
| परवाना | MIT |
| रेपॉझिटरी | https://github.com/raidkon-world/tq |

## इतर भाषा

सर्व भाषांतरांसाठी [दस्तऐवज सूची](../README.md) पहा.
