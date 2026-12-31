# Development, tests, and releases

## Repository layout

```text
cmd/tq/                 CLI entry point
internal/cli/           Flag parsing and runtime
internal/format/        JSON, TOML, YAML, and CSV conversion
internal/libjq/         CGO bridge to libjq
third_party/            Vendored jq 1.8.1 sources
docs/<lang>/            Documentation by language
install.sh              Unix installer
install.bat             Windows installer
```

## Build

```bash
make          # build libjq and bin/tq
make test     # unit tests
make cover    # tests; fails if coverage is below 100%
make clean
```

`internal/libjq` wraps `libjq` because `tq` executes filters with the real jq engine. That is what keeps the language compatible with jq 1.8.1.

## Tests

The project requires **100%** statement coverage of the Go packages:

```bash
make cover
```

CI runs the same target on every push and pull request to `master`.

## Releases

The **Release** workflow:

1. Creates a tag when started manually with a version such as `v0.0.1`, or runs from a pushed `v*` tag.
2. Runs tests.
3. Builds release binaries for Linux, macOS, and Windows on amd64 and arm64.
4. Publishes a GitHub Release with:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## License

`tq` is released under the **MIT License**. See [LICENSE](../../LICENSE).

`tq` embeds jq 1.8.1, which is also MIT-licensed. See [NOTICE](../../NOTICE).
