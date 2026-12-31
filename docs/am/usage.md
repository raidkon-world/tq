# አጠቃቀም

## ማጠቃለያ

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

ማጣሪያ ካልተሰጠ እና መደበኛ ግቤት ተርሚናል ካልሆነ `tq` `.` ይጠቀማል።

## JSON፣ ነባሪ ቅርጸት

`tq` የJSON እሴቶች ፍሰት ያነባል፣ እንደ `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

የJSON ትንተና የjq ተንታኝ ይጠቀማል፣ እንደ `NaN` እና `Infinity` ያሉ የjq ቅጥያዎችን ጨምሮ (ወደ IEEE ቁጥሮች ከተቀየሩ በኋላ ሁለቱም `null` ይሆናሉ፣ እንደ jq)።

የJSON ግቤት የJSONC አስተያየቶችንም (`//` እና `/* */`) ሊይዝ ይችላል። እንደ `"http://example.com"` ያሉ ሕብረቁምፊዎች አይቀየሩም። የJSON ውጤት የመጀመሪያውን ሰነድ ሲጠብቅ እነዚያ አስተያየቶች ይቀመጣሉ፦

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML እና CSV

የፋይል ስም በ`.toml`፣ `.yaml`፣ `.yml` ወይም `.csv` ሲያልቅ `tq` ያንን ቅርጸት በራስ-ሰር ይመርጣል:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

ለመደበኛ ግቤት ቅርጸቱን በግልጽ ያዘጋጁ:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

ወይም `--input-format json|toml|yaml|csv|auto` ይጠቀሙ።

### የCSV ህጎች

- በነባሪ የመጀመሪያው ረድፍ ራስጌ ተደርጎ ይቆጠራል። እያንዳንዱ ቀጣይ ረድፍ ነገር ይሆናል።
- `--csv-no-header` CSVን እንደ ድርድሮች ድርድር ያነባል።
- የCSV መስኮች ሕብረቁምፊዎች ናቸው። በማጣሪያ ውስጥ ይቀይሯቸው፣ ለምሳሌ `tonumber`።

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### የYAML እና TOML እሴቶች

- የYAML ሰነዶች ወደ የjq የውሂብ ሞዴል ይቀየራሉ። ብዙ የYAML ሰነዶች ብዙ የjq ግቤቶች ይሆናሉ።
- የTOML ሰንጠረዦች ነገሮች ይሆናሉ። የTOML ቀን-ሰዓቶች የRFC 3339 ሕብረቁምፊዎች ይሆናሉ።
- ውጤቱ በተመሳሳይ የTOML ወይም YAML ቅርጸት ሲቀር `tq` የመጀመሪያውን ሰነድ እንደገና ይጽፋል እና አስተያየቶችን ይጠብቃል።

## የውጤት ቅርጸቶች

ነባሪ ውጤት በሚያምር ሁኔታ የታተመ JSON ነው `-c` ካልተቀመጠ።

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- የTOML ውጤት እያንዳንዱ ውጤት ነገር መሆን አለበት።
- የCSV ውጤት እያንዳንዱ ውጤት ድርድር መሆን አለበት። የነገሮች ድርድሮች `--csv-no-header` ካልተቀመጠ የራስጌ ረድፍ ይጽፋሉ።
- ተመሳሳይ ቅርጸት ያለው የTOML እና YAML ውጤት ከግቤት ሰነድ አስተያየቶችን ይጠብቃል።
- JSON እንደ JSON ሲጻፍ የJSONC አስተያየቶች ይቀመጣሉ። `-c` አሁንም አስተያየት የሌለው ጥቅል JSON ይጽፋል።

## በቦታው ማረም

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` እያንዳንዱን ፋይል በጊዜያዊ ፋይል ይጽፋል ከዚያም የመጀመሪያውን ይተካል። ማጣሪያው ካልተሳካ የመጀመሪያው ፋይል አይቀየርም። በ`-i` ነባሪ የውጤት ቅርጸት የፋይሉን ቅርጸት ይከተላል፣ ስለዚህ `.json` ፋይል JSON ሆኖ ይቀራል እና `.toml` ፋይል TOML ሆኖ ይቀራል።

## ማጣሪያዎች

ማጣሪያ የjq ፕሮግራም ነው። የተለመዱ ቅጦች:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

ሼል `|`፣ `*` ወይም ክፍተቶችን እንዳያሰፋ ማጣሪያውን በጥቅስ ያስቀምጡ።

## ፋይሎች እና መደበኛ ግቤት

```bash
tq -c . a.json b.json
tq -c . *.toml
```

ፋይሎች ካልተሰጡ `tq` መደበኛ ግቤት ያነባል።

## ጥሬ ጽሑፍ

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## የመውጫ ሁኔታ

| ኮድ | ትርጉም |
|------|---------|
| 0 | ስኬት |
| 1 | `-e` እና የመጨረሻው ውጤት `false` ወይም `null` ነበር |
| 2 | የአጠቃቀም ወይም የስርዓት ስህተት |
| 3 | የማጣሪያ ማጠናቀር ስህተት |
| 4 | `-e` እና ምንም ውጤት አልተፈጠረም |
| 5 | የትንተና ወይም የአሂድ ጊዜ ስህተት |

`halt` እና `halt_error` እንደ jq ተመሳሳይ ኮዶችን ይጠቀማሉ።
