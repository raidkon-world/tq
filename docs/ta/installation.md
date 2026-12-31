# நிறுவல்

## முன்கூட்டியே உருவாக்கிய இருமங்களுக்கான தேவைகள்

- Linux, macOS அல்லது Windows
- amd64 அல்லது arm64
- வெளியீட்டு இருமத்திற்கு Go அல்லது C தொகுப்பி தேவையில்லை
- Linux வெளியீட்டு இருமங்கள் நிலையாக இணைக்கப்பட்டுள்ளன, glibc தேவையில்லை

## GitHub Releases இலிருந்து நிறுவுதல்

Linux மற்றும் macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows கட்டளை வரியுரை:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix நிறுவி `/usr/local/bin` எழுதக்கூடியதாக இருந்தால் அங்கு `tq` எழுதும், இல்லையெனில் `$HOME/.local/bin` இல். Windows நிறுவி `%LOCALAPPDATA%\tq\tq.exe` எழுதி அந்த அடைவை பயனர் `PATH` இல் சேர்க்கும்.

### நிறுவி சூழல் மாறிகள்

| மாறி | பொருள் |
|----------|---------|
| `TQ_VERSION` | வெளியீட்டு குறிச்சொல் போல `v0.0.1`. இயல்பு: `latest`. |
| `TQ_INSTALL_DIR` | இருமத்திற்கான இலக்கு அடைவு. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## கையேடு பதிவிறக்கம்

[சமீபத்திய வெளியீடு](https://github.com/raidkon-world/tq/releases/latest) இலிருந்து உங்கள் OS மற்றும் CPUக்கு பொருந்தும் கோப்பைப் பதிவிறக்கவும்:

| கோப்பு | தளம் |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | மூல காப்பகம் |
| `SHA256SUMS` | சரிபார்ப்புத் தொகைகள் |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

சரிபார்ப்புத் தொகைகளைச் சரிபார்க்கவும்:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## மூலத்திலிருந்து உருவாக்குதல்

தேவைகள்:

- Go 1.27 அல்லது புதியது
- `gcc` மற்றும் `make`
- `third_party/jq-1.8.1.tar.gz` இல் உள்ளடக்கப்பட்ட jq மூலங்கள்

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` `libjq`ஐ `.deps/install` இல் உருவாக்கி, பின்னர் CGO உடன் `tq`ஐ உருவாக்குகிறது.

## நிறுவல் நீக்கம்

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
