# Ci gaba, gwaje-gwaje, da fitarwa

## Tsarin ma'ajiya

```text
cmd/tq/                 Ƙofar shiga CLI
internal/cli/           Binciken tuta da lokacin aiki
internal/format/        Canza JSON, TOML, YAML, da CSV
internal/libjq/         Gadar CGO zuwa libjq
third_party/            Tushen jq 1.8.1 da aka haɗa
docs/<lang>/            Takardu bisa harshe
install.sh              Mai shigar Unix
install.bat             Mai shigar Windows
```

## Gini

```bash
make          # gina libjq da bin/tq
make test     # gwaje-gwajen raka'a
make cover    # gwaje-gwaje; ya kasa idan rufe ya ƙasa da 100%
make clean
```

`internal/libjq` yana nade `libjq` saboda `tq` yana gudanar da tacewa da ainihin injin jq. Wannan shine ke kiyaye harshe daidai da jq 1.8.1.

## Gwaje-gwaje

Aikin yana buƙatar rufe bayani **100%** na fakitin Go:

```bash
make cover
```

CI yana gudanar da wannan manufa a kowane push da pull request zuwa `master`.

## Fitarwa

Aikin **Release** yana gudana a kowane push zuwa `master`:

1. Yana karanta sigar daga `internal/cli/help.go`.
2. Yana tsallake sauran idan GitHub Release na wannan sigar ya riga ya kasance.
3. Yana gudanar da gwaje-gwaje.
4. Yana gina binary na fitarwa don Linux, macOS, da Windows a amd64 da arm64. Ana gina binary na Linux a cikin Alpine Docker kuma a haɗa su static da musl, don haka ba a buƙatar glibc.
5. Yana buga GitHub Release tare da:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Lasisi

Ana fitar da `tq` ƙarƙashin **Lasisi na MIT**. Duba [LICENSE](../../LICENSE).

`tq` yana haɗa jq 1.8.1, wanda kuma yana da lasisin MIT. Duba [NOTICE](../../NOTICE).
