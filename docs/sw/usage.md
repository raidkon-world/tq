# Matumizi

## Muhtasari

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Ikiwa hakuna kichujio na ingizo la kawaida si terminali, `tq` hutumia `.`.

## JSON, muundo chaguomsingi

`tq` husoma mtiririko wa thamani za JSON, kama `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

Uchanganuzi wa JSON hutumia kichanganuzi cha jq, pamoja na viendelezi vya jq kama `NaN` na `Infinity` (vyote viwili huwa `null` baada ya kubadilishwa kuwa nambari za IEEE, kama jq).

Ingizo la JSON linaweza pia kuwa na maoni ya JSONC (`//` na `/* */`). Mifuatano kama `"http://example.com"` haibadiliki. Pato la JSON linapohifadhi hati asili, maoni hayo yanabaki:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML na CSV

Jina la faili linapoishia kwa `.toml`, `.yaml`, `.yml`, au `.csv`, `tq` huchagua muundo huo kiotomatiki:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Kwa ingizo la kawaida, weka muundo wazi:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Au tumia `--input-format json|toml|yaml|csv|auto`.

### Kanuni za CSV

- Kwa chaguomsingi safu ya kwanza inachukuliwa kama kichwa. Kila safu inayofuata inakuwa kitu.
- `--csv-no-header` husoma CSV kama safu ya safu.
- Sehemu za CSV ni mifuatano. Zibadilishe katika kichujio, kwa mfano `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Thamani za YAML na TOML

- Hati za YAML hubadilishwa kuwa modeli ya data ya jq. Hati nyingi za YAML huwa ingizo nyingi za jq.
- Jedwali za TOML huwa vitu. Tarehe na saa za TOML huwa mifuatano ya RFC 3339.
- Pato linapobaki katika umbizo lile lile la TOML au YAML, `tq` huandika upya hati asili na kuhifadhi maoni.

## Miundo ya pato

Pato chaguomsingi ni JSON iliyopangwa isipokuwa `-c` imewekwa.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- Pato la TOML linahitaji kila matokeo kuwa kitu.
- Pato la CSV linahitaji kila matokeo kuwa safu. Safu za vitu huandika safu ya kichwa isipokuwa `--csv-no-header` imewekwa.
- Pato la TOML na YAML la umbizo lile lile linahifadhi maoni kutoka hati ya ingizo.
- Maoni ya JSONC yanahifadhiwa JSON inapoandikwa upya kama JSON. `-c` bado huandika JSON fupi bila maoni.

## Uhariri papo hapo

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` huandika kila faili kupitia faili la muda kisha hubadilisha asili. Kichujio kikishindwa, faili asili hubaki bila kubadilika. Kwa `-i`, umbizo chaguomsingi la pato hufuata umbizo la faili, hivyo faili `.json` hubaki JSON na faili `.toml` hubaki TOML.

## Vichujio

Kichujio ni programu ya jq. Mifumo ya kawaida:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Weka kichujio katika alama za nukuu ili ganda lisipanue `|`, `*`, au nafasi.

## Faili na ingizo la kawaida

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Ikiwa hakuna faili, `tq` husoma ingizo la kawaida.

## Maandishi ghafi

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Hali ya kutoka

| Msimbo | Maana |
|------|---------|
| 0 | Mafanikio |
| 1 | `-e` na pato la mwisho lilikuwa `false` au `null` |
| 2 | Hitilafu ya matumizi au mfumo |
| 3 | Hitilafu ya kukusanya kichujio |
| 4 | `-e` na hakuna pato lililotolewa |
| 5 | Hitilafu ya uchanganuzi au wakati wa utekelezaji |

`halt` na `halt_error` hutumia misimbo ileile kama jq.
