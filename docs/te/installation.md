# ఇన్‌స్టాలేషన్

## ముందుగా నిర్మించిన బైనరీల అవసరాలు

- Linux, macOS లేదా Windows
- amd64 లేదా arm64
- విడుదల బైనరీకి Go లేదా C కంపైలర్ అవసరం లేదు
- Linux విడుదల బైనరీలు స్టాటిక్‌గా లింక్ చేయబడ్డాయి మరియు glibc అవసరం లేదు

## GitHub Releases నుండి ఇన్‌స్టాల్

Linux మరియు macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows కమాండ్ ప్రాంప్ట్:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix ఇన్‌స్టాలర్ `/usr/local/bin` రాయదగినదైతే అక్కడ `tq` రాస్తుంది, లేకపోతే `$HOME/.local/bin`లో. Windows ఇన్‌స్టాలర్ `%LOCALAPPDATA%\tq\tq.exe` రాసి ఆ డైరెక్టరీని వినియోగదారు `PATH`కు జోడిస్తుంది.

### ఇన్‌స్టాలర్ పర్యావరణ వేరియబుల్స్

| వేరియబుల్ | అర్థం |
|----------|---------|
| `TQ_VERSION` | విడుదల ట్యాగ్ ఉదా. `v0.0.1`. డిఫాల్ట్: `latest`. |
| `TQ_INSTALL_DIR` | బైనరీ కోసం గమ్య డైరెక్టరీ. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## మాన్యువల్ డౌన్‌లోడ్

[తాజా విడుదల](https://github.com/raidkon-world/tq/releases/latest) నుండి మీ OS మరియు CPUకు సరిపోయే ఫైల్‌ను డౌన్‌లోడ్ చేయండి:

| ఫైల్ | ప్లాట్‌ఫారమ్ |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | సోర్స్ ఆర్కైవ్ |
| `SHA256SUMS` | చెక్‌సమ్‌లు |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

చెక్‌సమ్‌లను ధృవీకరించండి:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## సోర్స్ నుండి బిల్డ్

అవసరాలు:

- Go 1.27 లేదా కొత్తది
- `gcc` మరియు `make`
- `third_party/jq-1.8.1.tar.gz`లో చేర్చిన jq సోర్స్‌లు

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` `libjq`ను `.deps/install`లో నిర్మించి, తర్వాత CGOతో `tq`ను నిర్మిస్తుంది.

## అన్‌ఇన్‌స్టాల్

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
