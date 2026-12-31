# Kullanım

## Özet

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Süzgeç verilmezse ve standart girdi bir uçbirim değilse `tq` `.` kullanır.

## JSON, varsayılan biçim

`tq`, `jq` gibi bir JSON değer akışı okur:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON ayrıştırması jq ayrıştırıcısını kullanır; `NaN` ve `Infinity` gibi jq uzantıları dahildir (IEEE sayılara dönüştükten sonra ikisi de `null` olur, jq ile aynı).

JSON girdisi JSONC yorumları (`//` ve `/* */`) da içerebilir. `"http://example.com"` gibi dizeler değişmez. JSON çıktısı özgün belgeyi koruduğunda bu yorumlar saklanır:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML ve CSV

Dosya adı `.toml`, `.yaml`, `.yml` veya `.csv` ile bittiğinde `tq` o biçimi otomatik seçer:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Standart girdi için biçimi açıkça ayarlayın:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Veya `--input-format json|toml|yaml|csv|auto` kullanın.

### CSV kuralları

- Varsayılan olarak ilk satır başlık sayılır. Sonraki her satır bir nesne olur.
- `--csv-no-header` CSV’yi dizilerin dizisi olarak okur.
- CSV alanları dizelerdir. Bunları süzgeçte dönüştürün, örneğin `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML ve TOML değerleri

- YAML belgeleri jq veri modeline dönüştürülür. Birden fazla YAML belgesi birden fazla jq girdisi olur.
- TOML tabloları nesne olur. TOML tarih-saatleri RFC 3339 dizeleri olur.
- Çıktı aynı TOML veya YAML biçiminde kaldığında `tq` özgün belgeyi yeniden yazar ve yorumları korur.

## Çıktı biçimleri

Varsayılan çıktı, `-c` ayarlanmadıkça biçimlendirilmiş JSON’dur.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML çıktısı her sonucun bir nesne olmasını gerektirir.
- CSV çıktısı her sonucun bir dizi olmasını gerektirir. Nesne dizileri, `--csv-no-header` ayarlanmadıkça bir başlık satırı yazar.
- Aynı biçimdeki TOML ve YAML çıktısı girdi belgesindeki yorumları korur.
- JSON, JSON olarak yeniden yazıldığında JSONC yorumları korunur. `-c` hâlâ yorumsuz sıkıştırılmış JSON yazar.

## Yerinde düzenleme

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` her dosyayı geçici bir dosya üzerinden yazar ve ardından özgün dosyanın yerine koyar. Süzgeç başarısız olursa özgün dosya değişmez. `-i` ile varsayılan çıktı biçimi dosya biçimini izler; böylece `.json` dosyası JSON, `.toml` dosyası TOML olarak kalır.

## Süzgeçler

Süzgeç bir jq programıdır. Yaygın kalıplar:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Kabuğun `|`, `*` veya boşlukları genişletmemesi için süzgeci tırnak içine alın.

## Dosyalar ve standart girdi

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Dosya verilmezse `tq` standart girdiyi okur.

## Ham metin

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Çıkış durumu

| Kod | Anlam |
|------|---------|
| 0 | Başarı |
| 1 | `-e` ve son çıktı `false` veya `null` idi |
| 2 | Kullanım veya sistem hatası |
| 3 | Süzgeç derleme hatası |
| 4 | `-e` ve hiç çıktı üretilmedi |
| 5 | Ayrıştırma veya çalışma zamanı hatası |

`halt` ve `halt_error` jq ile aynı kodları kullanır.
