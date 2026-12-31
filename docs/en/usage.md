# Usage

## Synopsis

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

If no filter is given and standard input is not a terminal, `tq` uses `.`.

## JSON, the default

`tq` reads a stream of JSON values, the same way `jq` does:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON parsing uses the jq parser, including jq extensions such as `NaN` and `Infinity` (both become `null` after conversion to IEEE numbers, matching jq).

JSON input may also contain JSONC comments (`//` and `/* */`). Strings such as `"http://example.com"` are left unchanged. When JSON output keeps the original document, those comments are preserved:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML, and CSV

When a file name ends with `.toml`, `.yaml`, `.yml`, or `.csv`, `tq` selects that format automatically:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

For standard input, set the format explicitly:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Or use `--input-format json|toml|yaml|csv|auto`.

### CSV rules

- By default the first row is treated as a header. Each following row becomes an object.
- `--csv-no-header` reads CSV as an array of arrays.
- CSV fields are strings. Convert them in the filter, for example `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML and TOML values

- YAML documents are converted to the jq data model. Multiple YAML documents become multiple jq inputs.
- TOML tables become objects. TOML date-times become RFC 3339 strings.
- When output stays in the same TOML or YAML format, `tq` rewrites the original document and keeps comments.

## Output formats

Default output is JSON, pretty-printed unless `-c` is set.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML output requires each result to be an object.
- CSV output requires each result to be an array. Arrays of objects write a header row unless `--csv-no-header` is set.
- Same-format TOML and YAML output keeps comments from the input document.
- JSONC comments are kept when JSON is rewritten as JSON. `-c` still writes compact JSON without comments.

## In-place editing

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` writes each file through a temporary file and then replaces the original. If the filter fails, the original file stays unchanged. With `-i`, the default output format follows the file format, so a `.json` file stays JSON and a `.toml` file stays TOML.

## Filters

The filter is a jq program. Common patterns:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Quote the filter so the shell does not expand `|`, `*`, or spaces.

## Files and standard input

```bash
tq -c . a.json b.json
tq -c . *.toml
```

If no files are given, `tq` reads standard input.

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
| 1 | `-e` and the last output was `false` or `null` |
| 2 | Usage or system error |
| 3 | Filter compile error |
| 4 | `-e` and no output was produced |
| 5 | Parse or runtime error |

`halt` and `halt_error` use the same codes as jq.
