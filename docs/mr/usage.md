# वापर

## सारांश

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

फिल्टर न दिल्यास आणि मानक इनपुट टर्मिनल नसल्यास `tq` `.` वापरतो.

## JSON, डीफॉल्ट स्वरूप

`tq` JSON मूल्यांचा प्रवाह वाचतो, `jq` प्रमाणे:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON पार्सिंग jq पार्सर वापरते, `NaN` आणि `Infinity` सारख्या jq विस्तारांसह (IEEE संख्यांमध्ये रूपांतरानंतर दोन्ही `null` होतात, jq प्रमाणे).

## TOML, YAML आणि CSV

फाइल नाव `.toml`, `.yaml`, `.yml` किंवा `.csv` ने संपल्यास `tq` ते स्वरूप आपोआप निवडतो:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

मानक इनपुटसाठी स्वरूप स्पष्टपणे सेट करा:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

किंवा `--input-format json|toml|yaml|csv|auto` वापरा.

### CSV नियम

- डीफॉल्टनुसार पहिली ओळ शीर्षक मानली जाते. प्रत्येक पुढची ओळ ऑब्जेक्ट बनते.
- `--csv-no-header` CSV ला अॅरेच्या अॅरे म्हणून वाचतो.
- CSV फील्ड स्ट्रिंग आहेत. त्यांना फिल्टरमध्ये रूपांतरित करा, उदाहरणार्थ `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML आणि TOML मूल्ये

- YAML दस्तऐवज jq डेटा मॉडेलमध्ये रूपांतरित होतात. अनेक YAML दस्तऐवज अनेक jq इनपुट बनतात.
- TOML तक्ते ऑब्जेक्ट बनतात. TOML दिनांक-वेळ RFC 3339 स्ट्रिंग बनतात.
- रूपांतरानंतर TOML/YAML ऑब्जेक्ट कींचा क्रम हमी दिलेला नाही.

## आउटपुट स्वरूपे

डीफॉल्ट आउटपुट सुंदर मुद्रित JSON आहे, जोपर्यंत `-c` सेट नाही.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML आउटपुटसाठी प्रत्येक निकाल ऑब्जेक्ट असावा.
- CSV आउटपुटसाठी प्रत्येक निकाल अॅरे असावा. ऑब्जेक्टच्या अॅरे शीर्षक ओळ लिहितात जोपर्यंत `--csv-no-header` सेट नाही.

## फिल्टर

फिल्टर हा jq प्रोग्राम आहे. सामान्य नमुने:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

शेल `|`, `*` किंवा रिकाम्या जागा विस्तारू नये म्हणून फिल्टर अवतरणचिन्हात ठेवा.

## फाइल्स आणि मानक इनपुट

```bash
tq -c . a.json b.json
tq -c . *.toml
```

फाइल्स न दिल्यास `tq` मानक इनपुट वाचतो.

## कच्चा मजकूर

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## एक्झिट स्थिती

| कोड | अर्थ |
|------|---------|
| 0 | यश |
| 1 | `-e` आणि शेवटचा आउटपुट `false` किंवा `null` होता |
| 2 | वापर किंवा प्रणाली त्रुटी |
| 3 | फिल्टर कंपाइल त्रुटी |
| 4 | `-e` आणि कोणताही आउटपुट तयार झाला नाही |
| 5 | पार्स किंवा रनटाइम त्रुटी |

`halt` आणि `halt_error` jq प्रमाणेच कोड वापरतात.
