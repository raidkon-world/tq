# tq documentation

`tq` is a command-line processor in the style of [`jq`](https://jqlang.org/). It applies a **jq 1.8.1** filter to structured input and writes the result to standard output.

Unlike `jq`, `tq` can read **JSON, TOML, YAML, and CSV**. The filter language, flags, and exit codes follow jq 1.8.1. The engine is the real `libjq` library, so modules, `inputs`, `halt_error`, `--stream`, and other jq features behave as they do in `jq`.

## Contents

1. [Installation](installation.md)
2. [Usage](usage.md)
3. [Command-line reference](cli.md)
4. [Development, tests, and releases](development.md)

## What tq does

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Default input is JSON, matching `jq`.
- Files ending in `.toml`, `.yaml`, `.yml`, or `.csv` are detected automatically.
- Default output is JSON. YAML, TOML, and CSV output are available through flags.
- JSON input accepts JSONC comments (`//` and `/* */`). Same-format JSONC/TOML/YAML output keeps comments. `-i` edits files in place.
- The filter language is jq. See the [jq manual](https://jqlang.org/manual/) for the language itself.

## Quick examples

```bash
echo '[3, 1, 4, 1, 5]' | tq -c 'map(select(. > 2))'
# [3,4,5]

tq -c '.name' config.toml
tq -c '.database.host' values.yaml
tq -c 'map(.price | tonumber) | add' prices.csv

tq --yaml-input --yaml-output '.items[]' < data.yaml
tq --toml-input '.database.host' config.toml
tq --csv-input -c 'map(.price | tonumber) | add' prices.csv
```

## Project facts

| Item | Value |
|------|--------|
| Language | Go 1.27+ with CGO |
| jq engine | libjq 1.8.1 |
| Input formats | JSON, TOML, YAML, CSV |
| Output formats | JSON (default), TOML, YAML, CSV |
| License | MIT |
| Repository | https://github.com/raidkon-world/tq |

## Other languages

See the [documentation index](../README.md) for all available translations.
