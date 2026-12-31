# tq belgelendirmesi

`tq` [`jq`](https://jqlang.org/) tarzında bir komut satırı işlemcisidir. Yapılandırılmış girdiye bir **jq 1.8.1** süzgeci uygular ve sonucu standart çıktıya yazar.

`jq`’dan farklı olarak `tq` **JSON, TOML, YAML ve CSV** okuyabilir. Süzgeç dili, bayraklar ve çıkış kodları jq 1.8.1’i izler. Motor gerçek `libjq` kitaplığıdır; bu yüzden modüller, `inputs`, `halt_error`, `--stream` ve diğer jq özellikleri `jq` ile aynı davranır.

## İçindekiler

1. [Kurulum](installation.md)
2. [Kullanım](usage.md)
3. [Komut satırı başvurusu](cli.md)
4. [Geliştirme, testler ve sürümler](development.md)

## tq ne yapar

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Varsayılan girdi, `jq` ile aynı şekilde JSON’dur.
- `.toml`, `.yaml`, `.yml` veya `.csv` ile biten dosyalar otomatik algılanır.
- Varsayılan çıktı JSON’dur. YAML, TOML ve CSV çıktısı bayraklarla kullanılabilir.
- JSON girdisi JSONC yorumlarını (`//` ve `/* */`) kabul eder. Aynı biçimdeki JSONC/TOML/YAML çıktısı yorumları korur. `-i` dosyaları yerinde düzenler.
- Süzgeç dili jq’dur. Dilin kendisi için [jq kılavuzuna](https://jqlang.org/manual/) bakın.

## Hızlı örnekler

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

## Proje bilgileri

| Öğe | Değer |
|------|--------|
| Dil | Go 1.27+ with CGO |
| jq motoru | libjq 1.8.1 |
| Girdi biçimleri | JSON, TOML, YAML, CSV |
| Çıktı biçimleri | JSON (varsayılan), TOML, YAML, CSV |
| Lisans | MIT |
| Depo | https://github.com/raidkon-world/tq |

## Diğer diller

Tüm çeviriler için [belge dizinine](../README.md) bakın.
