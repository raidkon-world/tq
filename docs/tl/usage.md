# Paggamit

## Buod

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Kung walang filter at ang standard input ay hindi terminal, ginagamit ng `tq` ang `.`.

## JSON, ang default na format

Binabasa ng `tq` ang stream ng mga JSON value, tulad ng `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

Gumagamit ang JSON parsing ng jq parser, kasama ang mga extension ng jq gaya ng `NaN` at `Infinity` (parehong nagiging `null` pagkatapos i-convert sa IEEE numbers, tulad ng jq).

Maaari ring maglaman ang JSON input ng mga komento ng JSONC (`//` at `/* */`). Hindi nagbabago ang mga string gaya ng `"http://example.com"`. Kapag pinanatili ng JSON output ang orihinal na dokumento, nananatili ang mga komentong iyon:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML at CSV

Kapag nagtatapos ang pangalan ng file sa `.toml`, `.yaml`, `.yml`, o `.csv`, awtomatikong pinipili ng `tq` ang format na iyon:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Para sa standard input, itakda nang tahasan ang format:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

O gamitin ang `--input-format json|toml|yaml|csv|auto`.

### Mga panuntunan ng CSV

- Bilang default, itinuturing na header ang unang row. Ang bawat susunod na row ay nagiging object.
- Binabasa ng `--csv-no-header` ang CSV bilang array ng mga array.
- Ang mga field ng CSV ay string. I-convert ang mga ito sa filter, halimbawa `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Mga value ng YAML at TOML

- Kino-convert ang mga dokumento ng YAML sa data model ng jq. Ang maraming dokumento ng YAML ay nagiging maraming input ng jq.
- Nagiging object ang mga table ng TOML. Nagiging RFC 3339 string ang mga petsa-oras ng TOML.
- Kapag nanatili ang output sa parehong format na TOML o YAML, isinusulat muli ng `tq` ang orihinal na dokumento at pinapanatili ang mga komento.

## Mga format ng output

Ang default na output ay pretty-printed JSON maliban kung naka-set ang `-c`.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- Kailangan ng TOML output na ang bawat resulta ay object.
- Kailangan ng CSV output na ang bawat resulta ay array. Ang mga array ng object ay nagsusulat ng header row maliban kung naka-set ang `--csv-no-header`.
- Pinapanatili ng same-format na TOML at YAML output ang mga komento mula sa input na dokumento.
- Nananatili ang mga komento ng JSONC kapag muling isinulat ang JSON bilang JSON. Sumusulat pa rin ang `-c` ng compact na JSON nang walang komento.

## Pag-edit sa lugar

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

Isinusulat ng `-i` / `--in-place` ang bawat file sa pamamagitan ng pansamantalang file at pagkatapos ay pinapalitan ang orihinal. Kung mabigo ang filter, hindi nagbabago ang orihinal na file. Sa `-i`, sinusundan ng default na output format ang format ng file, kaya nananatiling JSON ang `.json` file at nananatiling TOML ang `.toml` file.
## Mga filter

Ang filter ay isang programang jq. Mga karaniwang pattern:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

I-quote ang filter para hindi palawakin ng shell ang `|`, `*`, o mga space.

## Mga file at standard input

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Kung walang file, binabasa ng `tq` ang standard input.

## Raw na teksto

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Exit status

| Code | Kahulugan |
|------|---------|
| 0 | Tagumpay |
| 1 | `-e` at ang huling output ay `false` o `null` |
| 2 | Error sa paggamit o sistema |
| 3 | Error sa pag-compile ng filter |
| 4 | `-e` at walang output na nalikha |
| 5 | Error sa parse o runtime |

Ginagamit ng `halt` at `halt_error` ang parehong code gaya ng jq.
