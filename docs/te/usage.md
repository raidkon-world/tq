# వినియోగం

## సారాంశం

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

ఫిల్టర్ ఇవ్వకపోతే మరియు ప్రామాణిక ఇన్‌పుట్ టెర్మినల్ కాకపోతే `tq` `.`ను ఉపయోగిస్తుంది.

## JSON, డిఫాల్ట్ ఫార్మాట్

`tq` JSON విలువల ప్రవాహాన్ని `jq` లాగే చదువుతుంది:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON పార్సింగ్ jq పార్సర్‌ను ఉపయోగిస్తుంది, `NaN` మరియు `Infinity` వంటి jq పొడిగింపులతో సహా (IEEE సంఖ్యలుగా మార్చిన తర్వాత రెండూ `null` అవుతాయి, jq లాగే).

## TOML, YAML మరియు CSV

ఫైల్ పేరు `.toml`, `.yaml`, `.yml` లేదా `.csv`తో ముగిసినప్పుడు `tq` ఆ ఫార్మాట్‌ను స్వయంచాలకంగా ఎంచుకుంటుంది:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

ప్రామాణిక ఇన్‌పుట్ కోసం ఫార్మాట్‌ను స్పష్టంగా సెట్ చేయండి:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

లేదా `--input-format json|toml|yaml|csv|auto` ఉపయోగించండి.

### CSV నియమాలు

- డిఫాల్ట్‌గా మొదటి వరుస హెడర్‌గా పరిగణించబడుతుంది. తర్వాతి ప్రతి వరుస ఒక ఆబ్జెక్ట్ అవుతుంది.
- `--csv-no-header` CSVను అర్రేల అర్రేగా చదువుతుంది.
- CSV ఫీల్డ్‌లు స్ట్రింగ్‌లు. వాటిని ఫిల్టర్‌లో మార్చండి, ఉదాహరణకు `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML మరియు TOML విలువలు

- YAML పత్రాలు jq డేటా మోడల్‌కు మార్చబడతాయి. బహుళ YAML పత్రాలు బహుళ jq ఇన్‌పుట్‌లు అవుతాయి.
- TOML పట్టికలు ఆబ్జెక్ట్‌లు అవుతాయి. TOML తేదీ-సమయాలు RFC 3339 స్ట్రింగ్‌లు అవుతాయి.
- మార్పిడి తర్వాత TOML/YAML ఆబ్జెక్ట్ కీల క్రమం హామీ ఇవ్వబడదు.

## అవుట్‌పుట్ ఫార్మాట్‌లు

డిఫాల్ట్ అవుట్‌పుట్ అందంగా ముద్రించిన JSON, `-c` సెట్ చేయకపోతే.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML అవుట్‌పుట్‌కు ప్రతి ఫలితం ఆబ్జెక్ట్ కావాలి.
- CSV అవుట్‌పుట్‌కు ప్రతి ఫలితం అర్రే కావాలి. ఆబ్జెక్ట్‌ల అర్రేలు `--csv-no-header` సెట్ చేయకపోతే హెడర్ వరుస రాస్తాయి.

## ఫిల్టర్‌లు

ఫిల్టర్ ఒక jq ప్రోగ్రామ్. సాధారణ నమూనాలు:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

షెల్ `|`, `*` లేదా ఖాళీలను విస్తరించకుండా ఫిల్టర్‌ను కోట్ చేయండి.

## ఫైళ్లు మరియు ప్రామాణిక ఇన్‌పుట్

```bash
tq -c . a.json b.json
tq -c . *.toml
```

ఫైళ్లు ఇవ్వకపోతే `tq` ప్రామాణిక ఇన్‌పుట్ చదువుతుంది.

## ముడి వచనం

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## ఎగ్జిట్ స్థితి

| కోడ్ | అర్థం |
|------|---------|
| 0 | విజయం |
| 1 | `-e` మరియు చివరి అవుట్‌పుట్ `false` లేదా `null` |
| 2 | వినియోగం లేదా సిస్టమ్ లోపం |
| 3 | ఫిల్టర్ కంపైల్ లోపం |
| 4 | `-e` మరియు అవుట్‌పుట్ ఉత్పత్తి కాలేదు |
| 5 | పార్స్ లేదా రన్‌టైమ్ లోపం |

`halt` మరియు `halt_error` jq లాంటి కోడ్‌లనే ఉపయోగిస్తాయి.
