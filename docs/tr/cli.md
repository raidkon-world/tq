# Komut satırı başvurusu

`tq --help` tam seçenek listesini yazdırır. Seçenekler jq 1.8.1 ile eşleşir, artı biçim bayrakları.

## jq uyumlu seçenekler

| Seçenek | Açıklama |
|--------|-------------|
| `-n`, `--null-input` | Tek girdi değeri olarak `null` kullan. |
| `-R`, `--raw-input` | Her girdi satırını dize olarak oku. |
| `-s`, `--slurp` | Tüm girdileri tek bir diziye oku. |
| `-c`, `--compact-output` | Biçimlendirilmiş JSON yerine sıkışık JSON. |
| `-r`, `--raw-output` | Dizeleri tırnaksız yaz. |
| `--raw-output0` | `-r` gibi, ve her değeri NUL ile bitir. |
| `-j`, `--join-output` | `-r` gibi, her değerden sonra satır sonu olmadan. |
| `-a`, `--ascii-output` | ASCII dışı karakterleri kaçır. |
| `-S`, `--sort-keys` | Çıktıda nesne anahtarlarını sırala. |
| `-C`, `--color-output` | Uçbirim olmasa da JSON’u renklendir. |
| `-M`, `--monochrome-output` | Rengi kapat. |
| `--tab` | Sekmelerle girinti yap. |
| `--indent n` | `n` boşlukla girinti yap (`-1` sekme demektir, en fazla `7`). |
| `--unbuffered` | Her çıktı değerinden sonra tamponu boşalt. |
| `--stream` | Girdiyi akış biçiminde ayrıştır. |
| `--stream-errors` | `--stream` gibi, ve ayrıştırma hatalarını dizi olarak bildir. |
| `--seq` | `application/json-seq` kullan (RS ile ayrılmış JSON). |
| `-f`, `--from-file` | Süzgeci bir dosyadan oku. |
| `-L`, `--library-path dir` | Modülleri `dir` dizininde ara. |
| `--arg name value` | `$name` değerini bir dizeye bağla. |
| `--argjson name value` | `$name` değerini bir JSON değerine bağla. |
| `--slurpfile name file` | `$name` değerini `file` içindeki JSON değerleri dizisine bağla. |
| `--rawfile name file` | `$name` değerini `file` ham içeriğine bağla. |
| `--args` | Kalan bağımsız değişkenler `$ARGS.positional` dizeleri olur. |
| `--jsonargs` | Kalan bağımsız değişkenler `$ARGS.positional` JSON değerleri olur. |
| `-e`, `--exit-status` | Çıkış kodunu son çıktı değerinden ayarla. |
| `-b`, `--binary` | jq uyumluluğu için kabul edilir. |
| `-V`, `--version` | Sürümü yazdır. |
| `--build-configuration` | Derleme bilgisini yazdır. |
| `-h`, `--help` | Yardımı yazdır. |
| `--` | Seçenek ayrıştırmayı durdur. |
| `--run-tests [file]` | jq test takımı biçimini çalıştır. |

Adlandırılmış bağımsız değişkenler `$ARGS.named` olarak da kullanılabilir. Konumsal bağımsız değişkenler `$ARGS.positional` değeridir.

## tq biçim seçenekleri

| Seçenek | Açıklama |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv` veya `auto` (varsayılan). |
| `--output-format f` | `json` (varsayılan), `toml`, `yaml` veya `csv`. |
| `--toml-input` | Şununla aynı `--input-format toml`. |
| `--yaml-input` | Şununla aynı `--input-format yaml`. |
| `--csv-input` | Şununla aynı `--input-format csv`. |
| `--toml-output` | Şununla aynı `--output-format toml`. |
| `--yaml-output` | Şununla aynı `--output-format yaml`. |
| `--csv-output` | Şununla aynı `--output-format csv`. |
| `--csv-no-header` | CSV’yi nesne yerine dizi olarak ele al. |
| `-i`, `--in-place` | Girdi dosyalarını yeniden yazar. Aynı biçimdeki JSONC/TOML/YAML çıktısı yorumları korur. |

## Ortam

| Değişken | Anlam |
|----------|---------|
| `JQ_COLORS` | libjq tarafından kullanılan renk şeması, jq ile aynı biçim. |
| `NO_COLOR` | Ayarlı ve boş değilse, `-C` verilmedikçe rengi kapatır. |

## Sürüm

```bash
tq --version
# tq-0.0.1 (jq-1.8.1)
```
