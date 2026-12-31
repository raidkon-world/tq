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
make cover    # tests; e go fail if coverage dey below 100%
make clean
```

`internal/libjq` dey wrap `libjq` because `tq` dey run filters with the real jq engine. Na that one keep the language compatible with jq 1.8.1.

## Tests

The project need **100%** statement coverage of the Go packages:

```bash
make cover
```

CI dey run the same target for every push and pull request go `master`.

## Releases

The **Release** workflow:

1. E go create tag when you start am by hand with version like `v0.0.1`, or e go run from pushed `v*` tag.
2. E go run tests.
3. E go build release binaries for Linux, macOS, and Windows for amd64 and arm64.
4. E go publish GitHub Release with:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## License

`tq` dey release under the **MIT License**. See [LICENSE](../../LICENSE).

`tq` dey embed jq 1.8.1, wey also get MIT license. See [NOTICE](../../NOTICE).
