# Command-line reference

`tq --help` dey print the full option list. Options match jq 1.8.1, plus format flags.

## Options wey match jq

| Option | Description |
|--------|-------------|
| `-n`, `--null-input` | Use `null` as the only input value. |
| `-R`, `--raw-input` | Read each input line as string. |
| `-s`, `--slurp` | Read all inputs into one array. |
| `-c`, `--compact-output` | Compact JSON instead of pretty-printed JSON. |
| `-r`, `--raw-output` | Write strings without quotes. |
| `--raw-output0` | Like `-r`, and end each value with NUL. |
| `-j`, `--join-output` | Like `-r`, without newline after each value. |
| `-a`, `--ascii-output` | Escape non-ASCII characters. |
| `-S`, `--sort-keys` | Sort object keys for output. |
| `-C`, `--color-output` | Color JSON even when e no be terminal. |
| `-M`, `--monochrome-output` | Turn color off. |
| `--tab` | Indent with tabs. |
| `--indent n` | Indent with `n` spaces (`-1` mean tabs, maximum `7`). |
| `--unbuffered` | Flush after each output value. |
| `--stream` | Parse input for streaming fashion. |
| `--stream-errors` | Like `--stream`, and report parse errors as arrays. |
| `--seq` | Use `application/json-seq` (RS-separated JSON). |
| `-f`, `--from-file` | Read the filter from file. |
| `-L`, `--library-path dir` | Search modules for directory `dir`. |
| `--arg name value` | Bind `$name` to string. |
| `--argjson name value` | Bind `$name` to JSON value. |
| `--slurpfile name file` | Bind `$name` to array of JSON values from `file`. |
| `--rawfile name file` | Bind `$name` to the raw contents of `file`. |
| `--args` | Remaining arguments go become `$ARGS.positional` strings. |
| `--jsonargs` | Remaining arguments go become `$ARGS.positional` JSON values. |
| `-e`, `--exit-status` | Set the exit code from the last output value. |
| `-b`, `--binary` | E dey accept am for jq compatibility. |
| `-V`, `--version` | Print the version. |
| `--build-configuration` | Print build information. |
| `-h`, `--help` | Print help. |
| `--` | Stop option parsing. |
| `--run-tests [file]` | Run the jq test suite format. |

Named arguments still dey available as `$ARGS.named`. Positional arguments na `$ARGS.positional`.

## tq format options

| Option | Description |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv`, or `auto` (default). |
| `--output-format f` | `json` (default), `toml`, `yaml`, or `csv`. |
| `--toml-input` | Same as `--input-format toml`. |
| `--yaml-input` | Same as `--input-format yaml`. |
| `--csv-input` | Same as `--input-format csv`. |
| `--toml-output` | Same as `--output-format toml`. |
| `--yaml-output` | Same as `--output-format yaml`. |
| `--csv-output` | Same as `--output-format csv`. |
| `--csv-no-header` | Treat CSV as arrays instead of objects. |
| `-i`, `--in-place` | Rewrite the input files. Same-format JSONC/TOML/YAML output dey keep comments. |

## Environment

| Variable | Meaning |
|----------|---------|
| `JQ_COLORS` | Color scheme wey libjq dey use, same format like jq. |
| `NO_COLOR` | If e set and e no empty, turn color off unless you give `-C`. |

## Version

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
