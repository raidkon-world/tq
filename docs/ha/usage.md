# Amfani

## Taƙaitawa

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Idan ba a ba da tacewa ba kuma shigarwar yau da kullum ba tasha ba ce, `tq` yana amfani da `.`.

## JSON, tsarin tsoho

`tq` yana karanta rafin ƙimar JSON, kamar `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

Binciken JSON yana amfani da mai bincike na jq, har da ƙarin jq kamar `NaN` da `Infinity` (duka biyu sun zama `null` bayan canzawa zuwa lambobin IEEE, kamar jq).

Shigarwar JSON na iya ƙunsar sharhin JSONC (`//` da `/* */`). Kirtani kamar `"http://example.com"` ba sa canzawa. Idan fitarwar JSON ta riƙe ainihin takarda, waɗannan sharhi suna kasancewa:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML da CSV

Lokacin da sunan fayil ya ƙare da `.toml`, `.yaml`, `.yml`, ko `.csv`, `tq` yana zaɓar wannan tsarin ta atomatik:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Don shigarwar yau da kullum, saita tsarin a sarari:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Ko amfani da `--input-format json|toml|yaml|csv|auto`.

### Dokokin CSV

- Ta tsoho ana ɗaukar layi na farko a matsayin take. Kowane layi na gaba ya zama abu.
- `--csv-no-header` yana karanta CSV a matsayin jerin jeraye.
- Filayen CSV sune kirtani. Canza su a cikin tacewa, misali `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Ƙimar YAML da TOML

- Takardun YAML ana canza su zuwa samfurin bayanan jq. Takardun YAML da yawa sun zama shigarwar jq da yawa.
- Teburin TOML sun zama abubuwa. Kwanan wata da lokacin TOML sun zama kirtanin RFC 3339.
- Idan fitarwa ta kasance a tsarin TOML ko YAML iri ɗaya, `tq` yana sake rubuta ainihin takarda kuma yana riƙe sharhi.

## Tsarukan fitarwa

Fitarwar tsoho ita ce JSON mai kyau sai dai idan an saita `-c`.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- Fitarwar TOML tana buƙatar kowane sakamako ya zama abu.
- Fitarwar CSV tana buƙatar kowane sakamako ya zama jeri. Jerin abubuwa suna rubuta layin take sai dai idan an saita `--csv-no-header`.
- Fitarwar TOML da YAML mai iri ɗaya tana riƙe sharhin takardar shigarwa.
- Ana riƙe sharhin JSONC idan an sake rubuta JSON a matsayin JSON. `-c` har yanzu yana rubuta JSON mai taƙaitawa ba tare da sharhi ba.

## Gyara a wuri

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` yana rubuta kowane fayil ta fayil na ɗan lokaci sannan ya maye gurbin asali. Idan tacewa ta gaza, ainihin fayil ba ya canzawa. Da `-i`, tsarin fitarwa na tsoho yana bin tsarin fayil, don haka fayil ɗin `.json` ya kasance JSON kuma fayil ɗin `.toml` ya kasance TOML.

## Tacewa

Tacewa shirin jq ne. Tsarukan gama gari:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Saka tacewa a cikin ƙididdiga don kada harsashi ya faɗaɗa `|`, `*`, ko sarari.

## Fayiloli da shigarwar yau da kullum

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Idan ba a ba da fayiloli ba, `tq` yana karanta shigarwar yau da kullum.

## Rubutu ɗanye

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Matsayin fita

| Lamba | Ma'ana |
|------|---------|
| 0 | Nasara |
| 1 | `-e` kuma fitarwar ƙarshe ita ce `false` ko `null` |
| 2 | Kuskuren amfani ko tsarin |
| 3 | Kuskuren tattara tacewa |
| 4 | `-e` kuma ba a samar da fitarwa ba |
| 5 | Kuskuren bincike ko lokacin aiki |

`halt` da `halt_error` suna amfani da lambobi iri ɗaya da jq.
