# उपयोग

## सारांश

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

यदि फ़िल्टर नहीं दिया गया और मानक इनपुट टर्मिनल नहीं है, तो `tq` `.` उपयोग करता है।

## JSON, डिफ़ॉल्ट प्रारूप

`tq` JSON मानों की धारा पढ़ता है, `jq` की तरह:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON पार्सिंग jq पार्सर से होती है, जिसमें `NaN` और `Infinity` जैसे jq विस्तार शामिल हैं (IEEE संख्याओं में बदलने के बाद दोनों `null` बन जाते हैं, jq के समान)।

## TOML, YAML और CSV

जब फ़ाइल नाम `.toml`, `.yaml`, `.yml` या `.csv` पर समाप्त होता है, `tq` वह प्रारूप स्वतः चुनता है:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

मानक इनपुट के लिए प्रारूप स्पष्ट रूप से सेट करें:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

या `--input-format json|toml|yaml|csv|auto` उपयोग करें।

### CSV नियम

- डिफ़ॉल्ट रूप से पहली पंक्ति शीर्षक मानी जाती है। प्रत्येक अगली पंक्ति एक ऑब्जेक्ट बनती है।
- `--csv-no-header` CSV को सरणियों की सरणी के रूप में पढ़ता है।
- CSV फ़ील्ड स्ट्रिंग हैं। उन्हें फ़िल्टर में बदलें, उदाहरण के लिए `tonumber`।

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML और TOML मान

- YAML दस्तावेज़ jq डेटा मॉडल में बदले जाते हैं। कई YAML दस्तावेज़ कई jq इनपुट बनते हैं।
- TOML तालिकाएँ ऑब्जेक्ट बनती हैं। TOML दिनांक-समय RFC 3339 स्ट्रिंग बनते हैं।
- रूपांतरण के बाद TOML/YAML ऑब्जेक्ट कुंजियों का क्रम सुनिश्चित नहीं है।

## आउटपुट प्रारूप

डिफ़ॉल्ट आउटपुट JSON है, `-c` सेट न होने पर सुंदर मुद्रित।

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML आउटपुट के लिए प्रत्येक परिणाम ऑब्जेक्ट होना चाहिए।
- CSV आउटपुट के लिए प्रत्येक परिणाम सरणी होना चाहिए। ऑब्जेक्ट की सरणियाँ शीर्षक पंक्ति लिखती हैं जब तक `--csv-no-header` सेट न हो।

## फ़िल्टर

फ़िल्टर एक jq प्रोग्राम है। सामान्य पैटर्न:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

फ़िल्टर को उद्धरण में रखें ताकि शेल `|`, `*` या रिक्त स्थान न फैलाए।

## फ़ाइलें और मानक इनपुट

```bash
tq -c . a.json b.json
tq -c . *.toml
```

यदि कोई फ़ाइल नहीं दी गई, तो `tq` मानक इनपुट पढ़ता है।

## कच्चा पाठ

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## निकास स्थिति

| कोड | अर्थ |
|------|---------|
| 0 | सफलता |
| 1 | `-e` और अंतिम आउटपुट `false` या `null` था |
| 2 | उपयोग या सिस्टम त्रुटि |
| 3 | फ़िल्टर संकलन त्रुटि |
| 4 | `-e` और कोई आउटपुट नहीं बना |
| 5 | पार्स या रनटाइम त्रुटि |

`halt` और `halt_error` jq जैसे ही कोड उपयोग करते हैं।
