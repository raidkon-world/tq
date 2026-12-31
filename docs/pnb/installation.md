# تنصیب

## تیار بائنریز کے تقاضے

- Linux، macOS یا Windows
- amd64 یا arm64
- ریلیز بائنری لئی Go یا C کمپائلر دی لوڑ نہیں
- Linux ریلیز بائنریز static لنک نیں تے glibc دی لوڑ نہیں

## GitHub Releases سے تنصیب

Linux اور macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows کمانڈ پرامپٹ:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix انسٹالر `tq` نوں `/usr/local/bin` وچ لکھدا اے جے اوہ ڈائریکٹری لکھن جوگی ہووے، نہیں تے `$HOME/.local/bin` وچ۔ Windows انسٹالر `%LOCALAPPDATA%\tq\tq.exe` لکھدا اے تے اوہ ڈائریکٹری صارف دے `PATH` وچ جوڑدا اے۔

### انسٹالر ماحولیاتی متغیرات

| متغیر | مطلب |
|----------|---------|
| `TQ_VERSION` | ریلیز ٹیگ جیسے `v0.0.1`۔ طے شدہ: `latest`۔ |
| `TQ_INSTALL_DIR` | بائنری کے لیے منزل ڈائریکٹری۔ |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## دستی ڈاؤن لوڈ

[تازہ ریلیز](https://github.com/raidkon-world/tq/releases/latest) توں اپنے OS تے CPU نال میل کھاندی فائل ڈاؤن لوڈ کرو:

| فائل | پلیٹ فارم |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | ماخذ آرکائیو |
| `SHA256SUMS` | چیک سم |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

چیک سم کی تصدیق:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## ماخذ سے تعمیر

تقاضے:

- Go 1.27 یا نیا
- `gcc` اور `make`
- `third_party/jq-1.8.1.tar.gz` میں شامل jq ماخذ

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` `libjq` نوں `.deps/install` وچ بناندا اے فیر CGO نال `tq` بناندا اے۔

## تنصیب ہٹانا

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
