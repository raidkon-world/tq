# tq documentation

`tq` na command-line processor wey dey like [`jq`](https://jqlang.org/). E dey apply **jq 1.8.1** filter for structured input and e dey write the result go standard output.

Unlike `jq`, `tq` fit read **JSON, TOML, YAML, and CSV**. The filter language, flags, and exit codes follow jq 1.8.1. The engine na the real `libjq` library, so modules, `inputs`, `halt_error`, `--stream`, and other jq features dey behave like for `jq`.

## Wetin dey inside

1. [How to install](installation.md)
2. [How to use am](usage.md)
3. [Command-line reference](cli.md)
4. [Development, tests, and releases](development.md)

## Wetin tq dey do

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Default input na JSON, like `jq`.
- Files wey end with `.toml`, `.yaml`, `.yml`, or `.csv` dey detect automatically.
- Default output na JSON. YAML, TOML, and CSV output dey available through flags.
- JSON input dey accept JSONC comments (`//` and `/* */`). Same-format JSONC/TOML/YAML output dey keep comments. `-i` dey edit files for place.
- The filter language na jq. See the [jq manual](https://jqlang.org/manual/) for the language itself.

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

See the [documentation index](../README.md) for all translations.
