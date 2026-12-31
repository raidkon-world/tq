# توسعه، آزمون‌ها و انتشارها

## ساختار مخزن

```text
cmd/tq/                 نقطهٔ ورود CLI
internal/cli/           تجزیهٔ پرچم و زمان اجرا
internal/format/        تبدیل JSON، TOML، YAML و CSV
internal/libjq/         پل CGO به libjq
third_party/            منابع همراه jq 1.8.1
docs/<lang>/            مستندات بر اساس زبان
install.sh              نصب‌کنندهٔ Unix
install.bat             نصب‌کنندهٔ Windows
```

## ساخت

```bash
make          # ساخت libjq و bin/tq
make test     # آزمون‌های واحد
make cover    # آزمون‌ها؛ اگر پوشش کمتر از ۱۰۰٪ باشد شکست می‌خورد
make clean
```

`internal/libjq` کتابخانهٔ `libjq` را می‌پوشاند زیرا `tq` فیلترها را با موتور واقعی jq اجرا می‌کند. همین زبان را با jq 1.8.1 سازگار نگه می‌دارد.

## آزمون‌ها

پروژه پوشش دستور **۱۰۰٪** بسته‌های Go را لازم دارد:

```bash
make cover
```

CI همان هدف را در هر push و pull request به `master` اجرا می‌کند.

## انتشارها

گردش‌کار **Release** با هر push به `master` اجرا می‌شود:

1. نسخه را از `internal/cli/help.go` می‌خواند.
2. اگر GitHub Release آن نسخه از قبل وجود داشته باشد، بقیه را رد می‌کند.
3. آزمون‌ها را اجرا می‌کند.
4. باینری‌های انتشار را برای Linux، macOS و Windows روی amd64 و arm64 می‌سازد. باینری‌های Linux در کانتینر Docker مربوط به Alpine ساخته و به‌صورت ایستا با musl پیوند می‌خورند، بنابراین به glibc نیاز نیست.
5. یک GitHub Release با این موارد منتشر می‌کند:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## مجوز

`tq` تحت **مجوز MIT** منتشر می‌شود. ببینید [LICENSE](../../LICENSE).

`tq` نسخهٔ jq 1.8.1 را دربر دارد که آن نیز مجوز MIT دارد. ببینید [NOTICE](../../NOTICE).
