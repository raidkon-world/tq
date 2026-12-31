# التثبيت

## متطلبات الملفات التنفيذية الجاهزة

- Linux أو macOS أو Windows
- amd64 أو arm64
- لا يلزم Go ولا مترجم C لملف تنفيذي صادر
- ملفات Linux التنفيذية للإصدار مربوطة ربطاً ساكناً ولا تحتاج glibc

## التثبيت من GitHub Releases

Linux وmacOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

موجه أوامر Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

مثبّت Unix يكتب `tq` إلى `/usr/local/bin` عندما يكون ذلك الدليل قابلاً للكتابة، وإلا إلى `$HOME/.local/bin`. مثبّت Windows يكتب `%LOCALAPPDATA%\tq\tq.exe` ويضيف ذلك الدليل إلى `PATH` للمستخدم.

### متغيرات بيئة المثبّت

| المتغير | المعنى |
|----------|---------|
| `TQ_VERSION` | وسم الإصدار مثل `v0.0.1`. الافتراضي: `latest`. |
| `TQ_INSTALL_DIR` | دليل الوجهة للملف التنفيذي. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## التنزيل اليدوي

نزّل الملف المطابق لنظامك ومعالجك من [أحدث إصدار](https://github.com/raidkon-world/tq/releases/latest):

| الملف | المنصة |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | أرشيف المصدر |
| `SHA256SUMS` | مجاميع التحقق |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

التحقق من المجاميع:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## البناء من المصدر

المتطلبات:

- Go 1.27 أو أحدث
- `gcc` و `make`
- مصادر jq المضمّنة في `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

يبني `make` مكتبة `libjq` في `.deps/install` ثم يبني `tq` مع CGO.

## إلغاء التثبيت

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
