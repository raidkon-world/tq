# Geliştirme, testler ve sürümler

## Depo düzeni

```text
cmd/tq/                 CLI giriş noktası
internal/cli/           Bayrak ayrıştırma ve çalışma zamanı
internal/format/        JSON, TOML, YAML ve CSV dönüşümü
internal/libjq/         libjq için CGO köprüsü
third_party/            Gömülü jq 1.8.1 kaynakları
docs/<lang>/            Dile göre belgelendirme
install.sh              Unix yükleyicisi
install.bat             Windows yükleyicisi
```

## Derleme

```bash
make          # libjq ve bin/tq derle
make test     # birim testleri
make cover    # testler; kapsam %100’ün altındaysa başarısız olur
make clean
```

`internal/libjq`, `libjq` kitaplığını sarar çünkü `tq` süzgeçleri gerçek jq motoruyla çalıştırır. Dili jq 1.8.1 ile uyumlu tutan budur.

## Testler

Proje, Go paketlerinde **%100** ifade kapsamı ister:

```bash
make cover
```

CI, `master` dalına her push ve pull request’te aynı hedefi çalıştırır.

## Sürümler

**Release** iş akışı:

1. `v0.0.1` gibi bir sürümle elle başlatıldığında etiket oluşturur veya itilmiş bir `v*` etiketinden çalışır.
2. Testleri çalıştırır.
3. Linux, macOS ve Windows için amd64 ve arm64 sürüm ikililerini derler.
4. Şunları içeren bir GitHub Release yayımlar:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Lisans

`tq` **MIT Lisansı** ile yayımlanır. Bakınız [LICENSE](../../LICENSE).

`tq`, yine MIT lisanslı olan jq 1.8.1’i gömer. Bakınız [NOTICE](../../NOTICE).
