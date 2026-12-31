# स्थापना

## तयार बायनरीसाठी आवश्यकता

- Linux, macOS किंवा Windows
- amd64 किंवा arm64
- रिलीझ बायनरीसाठी Go किंवा C कंपायलर लागत नाही
- Linux रिलीझ बायनरी स्टॅटिक लिंक केलेल्या आहेत आणि glibc लागत नाही

## GitHub Releases मधून स्थापना

Linux आणि macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows कमांड प्रॉम्प्ट:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix इंस्टॉलर `/usr/local/bin` लिहिण्यायोग्य असल्यास तिथे `tq` लिहितो, अन्यथा `$HOME/.local/bin` मध्ये. Windows इंस्टॉलर `%LOCALAPPDATA%\tq\tq.exe` लिहितो आणि ती डिरेक्टरी वापरकर्त्याच्या `PATH` मध्ये जोडतो.

### इंस्टॉलर पर्यावरण चल

| चल | अर्थ |
|----------|---------|
| `TQ_VERSION` | रिलीझ टॅग जसे `v0.0.1`. डीफॉल्ट: `latest`. |
| `TQ_INSTALL_DIR` | बायनरीसाठी गंतव्य डिरेक्टरी. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## मॅन्युअल डाउनलोड

[नवीनतम रिलीझ](https://github.com/raidkon-world/tq/releases/latest) मधून तुमच्या OS आणि CPU शी जुळणारी फाइल डाउनलोड करा:

| फाइल | प्लॅटफॉर्म |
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

चेकसम तपासा:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## स्रोतापासून बिल्ड

आवश्यकता:

- Go 1.27 किंवा नवीन
- `gcc` आणि `make`
- `third_party/jq-1.8.1.tar.gz` मधील समाविष्ट jq स्रोत

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` `libjq` ला `.deps/install` मध्ये बिल्ड करतो आणि नंतर CGO सह `tq` बिल्ड करतो.

## अनइंस्टॉल

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
