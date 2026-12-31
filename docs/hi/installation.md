# स्थापना

## पहले से बने बाइनरी के लिए आवश्यकताएँ

- Linux, macOS या Windows
- amd64 या arm64
- रिलीज़ बाइनरी के लिए Go या C कंपाइलर आवश्यक नहीं
- Linux रिलीज़ बाइनरी स्टैटिक रूप से लिंक हैं और glibc की आवश्यकता नहीं है

## GitHub Releases से स्थापना

Linux और macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows कमांड प्रॉम्प्ट:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix इंस्टॉलर `tq` को `/usr/local/bin` में लिखता है यदि वह निर्देशिका लिखने योग्य हो, अन्यथा `$HOME/.local/bin` में। Windows इंस्टॉलर `%LOCALAPPDATA%\tq\tq.exe` लिखता है और उस निर्देशिका को उपयोगकर्ता `PATH` में जोड़ता है।

### इंस्टॉलर पर्यावरण चर

| चर | अर्थ |
|----------|---------|
| `TQ_VERSION` | रिलीज़ टैग जैसे `v0.0.1`। डिफ़ॉल्ट: `latest`। |
| `TQ_INSTALL_DIR` | बाइनरी के लिए गंतव्य निर्देशिका। |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## मैन्युअल डाउनलोड

[नवीनतम रिलीज़](https://github.com/raidkon-world/tq/releases/latest) से अपने OS और CPU से मेल खाती फ़ाइल डाउनलोड करें:

| फ़ाइल | प्लेटफ़ॉर्म |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | स्रोत संग्रह |
| `SHA256SUMS` | चेकसम |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

चेकसम सत्यापित करें:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## स्रोत से निर्माण

आवश्यकताएँ:

- Go 1.27 या नया
- `gcc` और `make`
- `third_party/jq-1.8.1.tar.gz` में शामिल jq स्रोत

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` `libjq` को `.deps/install` में बनाता है और फिर CGO के साथ `tq` बनाता है।

## अनइंस्टॉल

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
