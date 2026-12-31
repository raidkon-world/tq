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

`internal/libjq` `libjq` نوں لپیٹدا اے کیونکہ `tq` فلٹرز اصل jq انجن نال چلاندا اے۔ ایہی زبان نوں jq 1.8.1 نال ہم آہنگ رکھدا اے۔

## ٹیسٹ

منصوبہ Go پیکجاں دا **100%** بیان کوریج منگدا اے:

```bash
make cover
```

CI `master` تے ہر push تے pull request تے اوہی ہدف چلاندا اے۔

## ریلیز

**Release** ورک فلو `master` تے ہر push تے چلدا اے:

1. `internal/cli/help.go` توں ورژن پڑھدا اے۔
2. جے اوس ورژن دا GitHub Release پہلاں موجود ہووے تے باقی چھڈ دیندا اے۔
3. ٹیسٹ چلاندا اے۔
4. Linux، macOS تے Windows دے amd64 تے arm64 لئی ریلیز بائنریز بناندا اے۔ Linux بائنریز Alpine Docker کنٹینر وچ بندیاں نیں تے musl نال static لنک ہوندیاں نیں، ایس لئی glibc دی لوڑ نہیں۔
5. ایہناں فائلاں نال GitHub Release شائع کردا اے:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## لائسنس

`tq` **MIT لائسنس** دے تحت جاری اے۔ ویکھو [LICENSE](../../LICENSE).

`tq` jq 1.8.1 شامل کردا اے، جیہدے کول وی MIT لائسنس اے۔ ویکھو [NOTICE](../../NOTICE).
