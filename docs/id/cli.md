# Referensi baris perintah

`tq --help` mencetak daftar opsi lengkap. Opsi sama dengan jq 1.8.1, ditambah bendera format.

## Opsi yang kompatibel dengan jq

| Opsi | Deskripsi |
|--------|-------------|
| `-n`, `--null-input` | Gunakan `null` sebagai satu-satunya nilai masukan. |
| `-R`, `--raw-input` | Baca setiap baris masukan sebagai string. |
| `-s`, `--slurp` | Baca semua masukan ke dalam satu larik. |
| `-c`, `--compact-output` | JSON ringkas alih-alih JSON yang dirapikan. |
| `-r`, `--raw-output` | Tulis string tanpa tanda kutip. |
| `--raw-output0` | Seperti `-r`, dan akhiri setiap nilai dengan NUL. |
| `-j`, `--join-output` | Seperti `-r`, tanpa baris baru setelah setiap nilai. |
| `-a`, `--ascii-output` | Escape karakter non-ASCII. |
| `-S`, `--sort-keys` | Urutkan kunci objek pada keluaran. |
| `-C`, `--color-output` | Warnai JSON meskipun bukan terminal. |
| `-M`, `--monochrome-output` | Nonaktifkan warna. |
| `--tab` | Indentasi dengan tab. |
| `--indent n` | Indentasi dengan `n` spasi (`-1` berarti tab, maksimum `7`). |
| `--unbuffered` | Kosongkan buffer setelah setiap nilai keluaran. |
| `--stream` | Urai masukan secara streaming. |
| `--stream-errors` | Seperti `--stream`, dan laporkan kesalahan uraian sebagai larik. |
| `--seq` | Gunakan `application/json-seq` (JSON dipisah RS). |
| `-f`, `--from-file` | Baca filter dari berkas. |
| `-L`, `--library-path dir` | Cari modul di direktori `dir`. |
| `--arg name value` | Ikat `$name` ke sebuah string. |
| `--argjson name value` | Ikat `$name` ke nilai JSON. |
| `--slurpfile name file` | Ikat `$name` ke larik nilai JSON dari `file`. |
| `--rawfile name file` | Ikat `$name` ke isi mentah `file`. |
| `--args` | Argumen tersisa menjadi string `$ARGS.positional`. |
| `--jsonargs` | Argumen tersisa menjadi nilai JSON `$ARGS.positional`. |
| `-e`, `--exit-status` | Tetapkan kode keluar dari nilai keluaran terakhir. |
| `-b`, `--binary` | Diterima demi kompatibilitas jq. |
| `-V`, `--version` | Cetak versi. |
| `--build-configuration` | Cetak informasi bangun. |
| `-h`, `--help` | Cetak bantuan. |
| `--` | Hentikan penguraian opsi. |
| `--run-tests [file]` | Jalankan format suite uji jq. |

Argumen bernama juga tersedia sebagai `$ARGS.named`. Argumen posisional adalah `$ARGS.positional`.

## Opsi format tq

| Opsi | Deskripsi |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv`, atau `auto` (bawaan). |
| `--output-format f` | `json` (bawaan), `toml`, `yaml`, atau `csv`. |
| `--toml-input` | Sama dengan `--input-format toml`. |
| `--yaml-input` | Sama dengan `--input-format yaml`. |
| `--csv-input` | Sama dengan `--input-format csv`. |
| `--toml-output` | Sama dengan `--output-format toml`. |
| `--yaml-output` | Sama dengan `--output-format yaml`. |
| `--csv-output` | Sama dengan `--output-format csv`. |
| `--csv-no-header` | Perlakukan CSV sebagai larik, bukan objek. |
| `-i`, `--in-place` | Menulis ulang berkas masukan. Keluaran JSONC/TOML/YAML dengan format yang sama mempertahankan komentar. |

## Lingkungan

| Variabel | Arti |
|----------|---------|
| `JQ_COLORS` | Skema warna yang dipakai libjq, format sama seperti jq. |
| `NO_COLOR` | Jika diatur dan tidak kosong, nonaktifkan warna kecuali `-C` diberikan. |

## Versi

```bash
tq --version
# tq-0.0.1 (jq-1.8.1)
```
