# tq

`tq` is a command-line processor in the style of [`jq`](https://jqlang.org/). It applies a **jq 1.8.1** filter to structured input and writes the result to standard output.

`tq` reads **JSON, TOML, YAML, and CSV**. The filter language, flags, and exit codes follow jq 1.8.1. Filters run on the real `libjq` engine, so modules, `inputs`, `halt_error`, `--stream`, and other jq features behave as they do in `jq`.

**Documentation:** [🇬🇧 English](docs/en/README.md) · [🇨🇳 中文](docs/zh-CN/README.md) · [🇮🇳 हिन्दी](docs/hi/README.md) · [🇪🇸 Español](docs/es/README.md) · [🇸🇦 العربية](docs/ar/README.md) · [🇫🇷 Français](docs/fr/README.md) · [🇧🇩 বাংলা](docs/bn/README.md) · [🇵🇹 Português](docs/pt/README.md) · [🇮🇩 Bahasa Indonesia](docs/id/README.md) · [🇵🇰 اردو](docs/ur/README.md) · [🇷🇺 Русский](docs/ru/README.md) · [🇩🇪 Deutsch](docs/de/README.md) · [🇯🇵 日本語](docs/ja/README.md) · [🇳🇬 Nigerian Pidgin](docs/pcm/README.md) · [🇪🇬 العربية المصرية](docs/arz/README.md) · [🇮🇳 मराठी](docs/mr/README.md) · [🇻🇳 Tiếng Việt](docs/vi/README.md) · [🇮🇳 తెలుగు](docs/te/README.md) · [🇹🇿 Kiswahili](docs/sw/README.md) · [🇳🇬 Hausa](docs/ha/README.md) · [🇹🇷 Türkçe](docs/tr/README.md) · [🇵🇰 پنجابی](docs/pnb/README.md) · [🇵🇭 Tagalog](docs/tl/README.md) · [🇮🇳 தமிழ்](docs/ta/README.md) · [🇭🇰 粵語](docs/yue/README.md) · [🇨🇳 吴语](docs/wuu/README.md) · [🇮🇷 فارسی](docs/fa/README.md) · [🇰🇷 한국어](docs/ko/README.md) · [🇪🇹 አማርኛ](docs/am/README.md) · [🇹🇭 ไทย](docs/th/README.md)

Full index: [docs/README.md](docs/README.md)

## Features

- jq 1.8.1 language and CLI compatibility
- JSON input and output by default
- JSONC comments (`//` and `/* */`) on JSON input
- TOML, YAML, and CSV input, including automatic detection from file extensions
- Optional TOML, YAML, and CSV output
- Same-format JSONC, TOML, and YAML rewrite keeps comments
- `-i` / `--in-place` edits files
- Prebuilt binaries for Linux, macOS, and Windows on amd64 and arm64
- Linux release binaries are statically linked and do not require glibc
- MIT license

## Installation

Linux and macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows Command Prompt:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Release assets:

| File | Platform |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Source archive |
| `install.sh` / `install.bat` | Installers |
| `SHA256SUMS` | Checksums |

Installer variables: `TQ_VERSION` (default `latest`) and `TQ_INSTALL_DIR`.

See [docs/en/installation.md](docs/en/installation.md) for manual download, checksum verification, and source builds.

## Build from source

Requires Go 1.27+, `gcc`, and `make`.

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` builds vendored `libjq` from `third_party/jq-1.8.1.tar.gz`, then builds `tq` with CGO.

## Usage

```text
tq [options] <jq filter> [file...]
```

```bash
echo '{"foo": 0}' | tq .
echo '[3, 1, 4, 1, 5]' | tq -c 'map(select(. > 2))'

tq -c . config.toml
tq -c '.name' values.yaml
tq -c '.[0].id' table.csv

tq --yaml-input --yaml-output '.items[]' < data.yaml
tq --toml-input '.database.host' config.toml
tq --csv-input -c 'map(.price | tonumber) | add' prices.csv
```

Default input is JSON, matching `jq`. Files ending in `.toml`, `.yaml`, `.yml`, or `.csv` are detected automatically. For standard input, set `--toml-input`, `--yaml-input`, `--csv-input`, or `--input-format`.

Default output is JSON. Use `--output-format yaml|toml|csv` or `--yaml-output`, `--toml-output`, `--csv-output`.

JSON input accepts JSONC comments (`//` and `/* */`). When the input and output formats match, `tq` rewrites the original JSONC, TOML, or YAML document and keeps comments, key order, and unchanged text. Use `-i` / `--in-place` to edit files safely:

```bash
tq '.port = 9090' config.json
tq --toml-output '.port = 9090' config.toml
tq -i '.port = 9090' config.toml
tq -i '.port = 9090' config.yaml
tq -i '.port = 9090' config.json
```

CSV uses the first row as a header unless `--csv-no-header` is set. CSV fields are strings.

More examples: [docs/en/usage.md](docs/en/usage.md)

## jq compatibility

`tq` supports jq 1.8.1 filters and the usual flags, including `-n`, `-R`, `-s`, `-c`, `-r`, `-j`, `-a`, `-S`, `-C`, `-M`, `-e`, `-i`, `-f`, `-L`, `--arg`, `--argjson`, `--slurpfile`, `--rawfile`, `--args`, `--jsonargs`, `--stream`, `--seq`, `--indent`, `--tab`, and `--run-tests`. The full list is in `tq --help` and [docs/en/cli.md](docs/en/cli.md).

Exit codes match jq:

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | `-e` and the last output was `false` or `null` |
| 2 | Usage or system error |
| 3 | Filter compile error |
| 4 | `-e` and no output was produced |
| 5 | Parse or runtime error |

## Tests

```bash
make test
make cover   # fails if statement coverage is below 100%
```

GitHub Actions runs the same coverage target on push and pull request. On every push to `master`, the Release workflow reads the version from the code. If a GitHub Release for that version already exists, it skips. Otherwise it creates the tag, builds the binaries, and publishes a GitHub Release.

## License

`tq` is released under the [MIT License](LICENSE).

`tq` embeds jq 1.8.1, which is also MIT-licensed. See [NOTICE](NOTICE).
