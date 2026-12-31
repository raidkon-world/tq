# Pag-develop, mga pagsubok, at mga release

## Ayos ng repository

```text
cmd/tq/                 Pasukan ng CLI
internal/cli/           Pag-parse ng flag at runtime
internal/format/        Conversion ng JSON, TOML, YAML, at CSV
internal/libjq/         CGO bridge papunta sa libjq
third_party/            Kasamang source ng jq 1.8.1
docs/<lang>/            Dokumentasyon ayon sa wika
install.sh              Unix installer
install.bat             Windows installer
```

## Build

```bash
make          # i-build ang libjq at bin/tq
make test     # unit test
make cover    # mga pagsubok; nabibigo kung mas mababa sa 100% ang coverage
make clean
```

Binabalot ng `internal/libjq` ang `libjq` dahil pinapatakbo ng `tq` ang mga filter gamit ang tunay na jq engine. Iyon ang nagpapanatiling compatible ang wika sa jq 1.8.1.

## Mga pagsubok

Kailangan ng proyekto ang **100%** statement coverage ng mga Go package:

```bash
make cover
```

Pinapatakbo ng CI ang parehong target sa bawat push at pull request papunta sa `master`.

## Mga release

Tumatakbo ang workflow na **Release** sa bawat push sa `master`:

1. Binabasa ang bersyon mula sa `internal/cli/help.go`.
2. Nilalaktawan ang natitira kung mayroon nang GitHub Release para sa bersyong iyon.
3. Pinapatakbo ang mga pagsubok.
4. Binubuo ang mga release binary para sa Linux, macOS, at Windows sa amd64 at arm64. Ang Linux binaries ay binubuo sa Alpine Docker container at statically linked sa musl, kaya hindi kailangan ang glibc.
5. Naglalathala ng GitHub Release na may:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Lisensya

Inilalabas ang `tq` sa ilalim ng **MIT License**. Tingnan ang [LICENSE](../../LICENSE).

Isinasama ng `tq` ang jq 1.8.1, na may MIT license din. Tingnan ang [NOTICE](../../NOTICE).
