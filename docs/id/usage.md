# Penggunaan

## Sinopsis

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Jika tidak ada filter dan masukan standar bukan terminal, `tq` memakai `.`.

## JSON, format bawaan

`tq` membaca aliran nilai JSON, sama seperti `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

Penguraian JSON memakai pengurai jq, termasuk ekstensi jq seperti `NaN` dan `Infinity` (keduanya menjadi `null` setelah dikonversi ke bilangan IEEE, sama seperti jq).

Masukan JSON juga dapat berisi komentar JSONC (`//` dan `/* */`). String seperti `"http://example.com"` tidak diubah. Jika keluaran JSON mempertahankan dokumen asli, komentar itu disimpan:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML dan CSV

Jika nama berkas berakhiran `.toml`, `.yaml`, `.yml`, atau `.csv`, `tq` memilih format itu secara otomatis:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Untuk masukan standar, tetapkan format secara eksplisit:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Atau gunakan `--input-format json|toml|yaml|csv|auto`.

### Aturan CSV

- Secara bawaan baris pertama dianggap sebagai tajuk. Setiap baris berikutnya menjadi objek.
- `--csv-no-header` membaca CSV sebagai larik dari larik.
- Bidang CSV adalah string. Ubah di filter, misalnya dengan `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Nilai YAML dan TOML

- Dokumen YAML dikonversi ke model data jq. Beberapa dokumen YAML menjadi beberapa masukan jq.
- Tabel TOML menjadi objek. Tanggal-waktu TOML menjadi string RFC 3339.
- Jika keluaran tetap dalam format TOML atau YAML yang sama, `tq` menulis ulang dokumen asli dan mempertahankan komentar.

## Format keluaran

Keluaran bawaan adalah JSON yang dirapikan kecuali `-c` diatur.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- Keluaran TOML mensyaratkan setiap hasil berupa objek.
- Keluaran CSV mensyaratkan setiap hasil berupa larik. Larik objek menulis baris tajuk kecuali `--csv-no-header` diatur.
- Keluaran TOML dan YAML dengan format yang sama mempertahankan komentar dari dokumen masukan.
- Komentar JSONC dipertahankan saat JSON ditulis ulang sebagai JSON. `-c` tetap menulis JSON ringkas tanpa komentar.

## Penyuntingan di tempat

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` menulis setiap berkas melalui berkas sementara lalu mengganti yang asli. Jika filter gagal, berkas asli tidak berubah. Dengan `-i`, format keluaran bawaan mengikuti format berkas, sehingga berkas `.json` tetap JSON dan berkas `.toml` tetap TOML.

## Filter

Filter adalah program jq. Pola umum:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Kutip filter agar shell tidak mengembangkan `|`, `*`, atau spasi.

## Berkas dan masukan standar

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Jika tidak ada berkas, `tq` membaca masukan standar.

## Teks mentah

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Status keluar

| Kode | Arti |
|------|---------|
| 0 | Berhasil |
| 1 | `-e` dan keluaran terakhir adalah `false` atau `null` |
| 2 | Kesalahan penggunaan atau sistem |
| 3 | Kesalahan kompilasi filter |
| 4 | `-e` dan tidak ada keluaran yang dihasilkan |
| 5 | Kesalahan uraian atau saat jalan |

`halt` dan `halt_error` memakai kode yang sama seperti jq.
