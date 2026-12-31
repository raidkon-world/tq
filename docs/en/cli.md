# Command-line reference

`tq --help` prints the full option list. Options match jq 1.8.1, plus format flags and `-i` / `--in-place`.

## jq-compatible options

| Option | Description |
|--------|-------------|
| `-n`, `--null-input` | Use `null` as the single input value. |
| `-R`, `--raw-input` | Read each input line as a string. |
| `-s`, `--slurp` | Read all inputs into one array. |
| `-c`, `--compact-output` | Compact JSON instead of pretty-printed JSON. |
| `-r`, `--raw-output` | Write strings without quotes. |
| `--raw-output0` | Like `-r`, and end each value with NUL. |
| `-j`, `--join-output` | Like `-r`, without a newline after each value. |
| `-a`, `--ascii-output` | Escape non-ASCII characters. |
| `-S`, `--sort-keys` | Sort object keys on output. |
| `-C`, `--color-output` | Colorize JSON even when not a terminal. |
| `-M`, `--monochrome-output` | Disable color. |
| `--tab` | Indent with tabs. |
| `--indent n` | Indent with `n` spaces (`-1` means tabs, maximum `7`). |
| `--unbuffered` | Flush after each output value. |
| `--stream` | Parse input in streaming fashion. |
| `--stream-errors` | Like `--stream`, and report parse errors as arrays. |
| `--seq` | Use `application/json-seq` (RS-separated JSON). |
| `-f`, `--from-file` | Read the filter from a file. |
| `-L`, `--library-path dir` | Search modules in `dir`. |
| `--arg name value` | Bind `$name` to a string. |
| `--argjson name value` | Bind `$name` to a JSON value. |
| `--slurpfile name file` | Bind `$name` to an array of JSON values from `file`. |
| `--rawfile name file` | Bind `$name` to the raw contents of `file`. |
| `--args` | Remaining arguments become `$ARGS.positional` strings. |
| `--jsonargs` | Remaining arguments become `$ARGS.positional` JSON values. |
| `-e`, `--exit-status` | Set the exit code from the last output value. |
| `-b`, `--binary` | Accepted for jq compatibility. |
| `-V`, `--version` | Print the version. |
| `--build-configuration` | Print build information. |
| `-h`, `--help` | Print help. |
| `--` | Stop option parsing. |
| `--run-tests [file]` | Run the jq test suite format. |

Named arguments are also available as `$ARGS.named`. Positional arguments are `$ARGS.positional`.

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
| `-i`, `--in-place` | Rewrite the input files. Same-format JSONC/TOML/YAML output keeps comments. |

## Environment

| Variable | Meaning |
|----------|---------|
| `JQ_COLORS` | Color scheme used by libjq, same format as jq. |
| `NO_COLOR` | If set and not empty, disable color unless `-C` is given. |

## Version

```bash
tq --version
# tq-0.0.1 (jq-1.8.1)
```
