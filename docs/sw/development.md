# Maendeleo, majaribio, na matoleo

## Mpangilio wa hazina

```text
cmd/tq/                 Kuingia kwa CLI
internal/cli/           Uchanganuzi wa bendera na utekelezaji
internal/format/        Ubadilishaji wa JSON, TOML, YAML, na CSV
internal/libjq/         Daraja la CGO hadi libjq
third_party/            Chanzo cha jq 1.8.1 kilichojumuishwa
docs/<lang>/            Nyaraka kwa lugha
install.sh              Kisakinishi cha Unix
install.bat             Kisakinishi cha Windows
```

## Ujenzi

```bash
make          # jenga libjq na bin/tq
make test     # majaribio ya kitengo
make cover    # majaribio; hushindwa ikiwa ufunikaji ni chini ya 100%
make clean
```

`internal/libjq` hufunika `libjq` kwa sababu `tq` hutekeleza vichujio kwa injini halisi ya jq. Hilo ndilo linaloweka lugha iwe sawa na jq 1.8.1.

## Majaribio

Mradi unahitaji ufunikaji wa taarifa wa **100%** wa vifurushi vya Go:

```bash
make cover
```

CI huendesha lengo lilelile kwenye kila push na pull request kwenda `master`.

## Matoleo

Mtiririko wa kazi wa **Release** huendeshwa kwa kila push kwenda `master`:

1. Husoma toleo kutoka `internal/cli/help.go`.
2. Huruka yaliyobaki ikiwa GitHub Release ya toleo hilo tayari ipo.
3. Huendesha majaribio.
4. Hujenga binary za toleo kwa Linux, macOS, na Windows kwenye amd64 na arm64. Binary za Linux hujengwa kwenye kontena ya Docker ya Alpine na huunganishwa static na musl, kwa hiyo hazihitaji glibc.
5. Huchapisha GitHub Release yenye:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Leseni

`tq` hutolewa chini ya **Leseni ya MIT**. Tazama [LICENSE](../../LICENSE).

`tq` hujumuisha jq 1.8.1, ambayo pia ina leseni ya MIT. Tazama [NOTICE](../../NOTICE).
