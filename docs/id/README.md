# Dokumentasi tq

`tq` adalah pemroses baris perintah bergaya [`jq`](https://jqlang.org/). Ia menerapkan filter **jq 1.8.1** pada masukan terstruktur dan menulis hasilnya ke keluaran standar.

Berbeda dari `jq`, `tq` dapat membaca **JSON, TOML, YAML, dan CSV**. Bahasa filter, bendera, dan kode keluar mengikuti jq 1.8.1. Mesinnya adalah pustaka `libjq` yang sesungguhnya, sehingga modul, `inputs`, `halt_error`, `--stream`, dan fitur jq lainnya berperilaku seperti di `jq`.

## Daftar isi

1. [Pemasangan](installation.md)
2. [Penggunaan](usage.md)
3. [Referensi baris perintah](cli.md)
4. [Pengembangan, pengujian, dan rilis](development.md)

## Apa yang dilakukan tq

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Masukan bawaan adalah JSON, sama seperti `jq`.
- Berkas yang berakhiran `.toml`, `.yaml`, `.yml`, atau `.csv` dideteksi secara otomatis.
- Keluaran bawaan adalah JSON. Keluaran YAML, TOML, dan CSV tersedia melalui bendera.
- Masukan JSON menerima komentar JSONC (`//` dan `/* */`). Keluaran JSONC/TOML/YAML dengan format yang sama mempertahankan komentar. `-i` menyunting berkas di tempat.
- Bahasa filter adalah jq. Lihat [manual jq](https://jqlang.org/manual/) untuk bahasanya sendiri.

## Contoh singkat

```bash
echo '[3, 1, 4, 1, 5]' | tq -c 'map(select(. > 2))'
# [3,4,5]

tq -c '.name' config.toml
tq -c '.database.host' values.yaml
tq -c 'map(.price | tonumber) | add' prices.csv

tq --yaml-input --yaml-output '.items[]' < data.yaml
tq --toml-input '.database.host' config.toml
tq --csv-input -c 'map(.price | tonumber) | add' prices.csv
```

## Fakta proyek

| Butir | Nilai |
|------|--------|
| Bahasa | Go 1.27+ with CGO |
| Mesin jq | libjq 1.8.1 |
| Format masukan | JSON, TOML, YAML, CSV |
| Format keluaran | JSON (bawaan), TOML, YAML, CSV |
| Lisensi | MIT |
| Repositori | https://github.com/raidkon-world/tq |

## Bahasa lain

Lihat [indeks dokumentasi](../README.md) untuk semua terjemahan.
