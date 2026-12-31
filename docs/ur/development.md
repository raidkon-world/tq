# ترقی، ٹیسٹ اور ریلیز

## ذخیرے کی ساخت

```text
cmd/tq/                 CLI داخلہ نقطہ
internal/cli/           جھنڈوں کا تجزیہ اور رن ٹائم
internal/format/        JSON، TOML، YAML اور CSV تبدیلی
internal/libjq/         libjq کے لیے CGO پل
third_party/            شامل jq 1.8.1 ماخذ
docs/<lang>/            زبان کے مطابق دستاویزات
install.sh              Unix انسٹالر
install.bat             Windows انسٹالر
```

## تعمیر

```bash
make          # libjq اور bin/tq بنائیں
make test     # یونٹ ٹیسٹ
make cover    # ٹیسٹ؛ کوریج 100% سے کم ہو تو ناکام
make clean
```

`internal/libjq` `libjq` کو لپیٹتا ہے کیونکہ `tq` فلٹرز اصل jq انجن سے چلاتا ہے۔ یہی زبان کو jq 1.8.1 کے ساتھ ہم آہنگ رکھتا ہے۔

## ٹیسٹ

منصوبہ Go پیکجز کا **100%** بیان کوریج مانگتا ہے:

```bash
make cover
```

CI `master` پر ہر push اور pull request پر وہی ہدف چلاتا ہے۔

## ریلیز

**Release** ورک فلو `master` پر ہر push پر چلتا ہے:

1. `internal/cli/help.go` سے ورژن پڑھتا ہے۔
2. اگر اس ورژن کا GitHub Release پہلے سے موجود ہو تو باقی چھوڑ دیتا ہے۔
3. ٹیسٹ چلاتا ہے۔
4. Linux، macOS اور Windows کے amd64 اور arm64 کے لیے ریلیز بائنریز بناتا ہے۔ Linux بائنریز Alpine Docker کنٹینر میں بنتی ہیں اور musl کے ساتھ static لنک ہوتی ہیں، اس لیے glibc درکار نہیں۔
5. ان فائلوں کے ساتھ GitHub Release شائع کرتا ہے:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## لائسنس

`tq` **MIT لائسنس** کے تحت جاری ہے۔ دیکھیں [LICENSE](../../LICENSE).

`tq` jq 1.8.1 شامل کرتا ہے، جو بھی MIT لائسنس یافتہ ہے۔ دیکھیں [NOTICE](../../NOTICE).
