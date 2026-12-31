# Pengembangan, pengujian, dan rilis

## Tata letak repositori

```text
cmd/tq/                 Titik masuk CLI
internal/cli/           Penguraian bendera dan runtime
internal/format/        Konversi JSON, TOML, YAML, dan CSV
internal/libjq/         Jembatan CGO ke libjq
third_party/            Sumber jq 1.8.1 yang disertakan
docs/<lang>/            Dokumentasi menurut bahasa
install.sh              Pemasang Unix
install.bat             Pemasang Windows
```

## Bangun

```bash
make          # bangun libjq dan bin/tq
make test     # uji unit
make cover    # uji; gagal jika cakupan di bawah 100%
make clean
```

`internal/libjq` membungkus `libjq` karena `tq` menjalankan filter dengan mesin jq yang sesungguhnya. Itulah yang menjaga bahasa tetap kompatibel dengan jq 1.8.1.

## Pengujian

Proyek mensyaratkan cakupan pernyataan **100%** pada paket Go:

```bash
make cover
```

CI menjalankan target yang sama pada setiap push dan pull request ke `master`.

## Rilis

Alur kerja **Release** berjalan pada setiap push ke `master`:

1. Membaca versi dari `internal/cli/help.go`.
2. Melewati sisanya jika GitHub Release untuk versi itu sudah ada.
3. Menjalankan pengujian.
4. Membangun biner rilis untuk Linux, macOS, dan Windows pada amd64 dan arm64. Biner Linux dibangun di kontainer Docker Alpine dan ditautkan secara statis ke musl, sehingga tidak memerlukan glibc.
5. Menerbitkan GitHub Release dengan:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Lisensi

`tq` dirilis di bawah **Lisensi MIT**. Lihat [LICENSE](../../LICENSE).

`tq` menyematkan jq 1.8.1, yang juga berlisensi MIT. Lihat [NOTICE](../../NOTICE).
