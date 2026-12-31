# نصب

## نیازمندی‌های باینری‌های آماده

- Linux، macOS یا Windows
- amd64 یا arm64
- برای باینری انتشار به Go یا کامپایلر C نیاز نیست
- باینری‌های انتشار Linux به‌صورت ایستا پیوند خورده‌اند و به glibc نیاز ندارند

## نصب از GitHub Releases

Linux و macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

خط فرمان Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

نصب‌کنندهٔ Unix اگر `/usr/local/bin` قابل نوشتن باشد `tq` را آنجا می‌نویسد، وگرنه در `$HOME/.local/bin`. نصب‌کنندهٔ Windows فایل `%LOCALAPPDATA%\tq\tq.exe` را می‌نویسد و آن پوشه را به `PATH` کاربر می‌افزاید.

### متغیرهای محیطی نصب‌کننده

| متغیر | معنا |
|----------|---------|
| `TQ_VERSION` | برچسب انتشار مانند `v0.0.1`. پیش‌فرض: `latest`. |
| `TQ_INSTALL_DIR` | پوشهٔ مقصد برای باینری. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## بارگیری دستی

پروندهٔ متناسب با سیستم‌عامل و پردازنده را از [آخرین انتشار](https://github.com/raidkon-world/tq/releases/latest) بگیرید:

| پرونده | سکو |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | بایگانی منبع |
| `SHA256SUMS` | جمع‌آزماها |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

بررسی جمع‌آزماها:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## ساخت از منبع

نیازمندی‌ها:

- Go 1.27 یا جدیدتر
- `gcc` و `make`
- منابع jq همراه در `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` کتابخانهٔ `libjq` را در `.deps/install` می‌سازد و سپس `tq` را با CGO می‌سازد.

## حذف نصب

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
