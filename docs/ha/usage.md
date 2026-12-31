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
- Tsarin maɓallan abu daga TOML/YAML ba a tabbatar da shi ba bayan canzawa.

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
