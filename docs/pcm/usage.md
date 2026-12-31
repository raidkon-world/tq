# How to use am

## Synopsis

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

If you no give filter and standard input no be terminal, `tq` go use `.`.

## JSON, the default format

`tq` dey read stream of JSON values, same way `jq` dey do:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON parsing dey use the jq parser, including jq extensions like `NaN` and `Infinity` (both go become `null` after convert to IEEE numbers, like jq).

JSON input fit still get JSONC comments (`//` and `/* */`). Strings like `"http://example.com"` no dey change. When JSON output keep the original document, those comments go remain:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML and CSV

When file name end with `.toml`, `.yaml`, `.yml`, or `.csv`, `tq` go select that format automatically:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

For standard input, set the format clear:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Or use `--input-format json|toml|yaml|csv|auto`.

### CSV rules

- By default the first row na header. Every next row go become object.
- `--csv-no-header` dey read CSV as array of arrays.
- CSV fields na strings. Convert dem for the filter, for example `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML and TOML values

- YAML documents dey convert to the jq data model. Many YAML documents go become many jq inputs.
- TOML tables go become objects. TOML date-times go become RFC 3339 strings.
- When output stay for the same TOML or YAML format, `tq` go rewrite the original document and keep comments.

## Output formats

Default output na JSON wey pretty-print unless you set `-c`.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML output need every result to be object.
- CSV output need every result to be array. Arrays of objects go write header row unless you set `--csv-no-header`.
- Same-format TOML and YAML output dey keep comments from the input document.
- JSONC comments dey remain when JSON dey rewrite as JSON. `-c` still dey write compact JSON without comments.

## Edit for place

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` dey write each file through temporary file then e replace the original. If the filter fail, the original file go stay as e be. With `-i`, default output format go follow the file format, so `.json` file go stay JSON and `.toml` file go stay TOML.

## Filters

The filter na jq program. Common patterns:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Quote the filter so the shell no go expand `|`, `*`, or spaces.

## Files and standard input

```bash
tq -c . a.json b.json
tq -c . *.toml
```

If you no give files, `tq` go read standard input.

## Raw text

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Exit status

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | `-e` and the last output na `false` or `null` |
| 2 | Usage or system error |
| 3 | Filter compile error |
| 4 | `-e` and no output come out |
| 5 | Parse or runtime error |

`halt` and `halt_error` dey use the same codes like jq.
