# መጫን

## ለቀድሞ የተገነቡ ባይነሪዎች መስፈርቶች

- Linux፣ macOS ወይም Windows
- amd64 ወይም arm64
- ለልቀት ባይነሪ Go ወይም የC አጠናቃሪ አያስፈልግም
- የLinux የልቀት ባይነሪዎች በstatic ተገናኝተዋል እና glibc አያስፈልጋቸውም

## ከGitHub Releases መጫን

Linux እና macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

የWindows ትዕዛዝ ጥያቄ:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

የUnix ጫኝ `/usr/local/bin` ሊጻፍ ከቻለ `tq`ን እዚያ ይጽፋል፣ ካልሆነ ወደ `$HOME/.local/bin`። የWindows ጫኝ `%LOCALAPPDATA%\tq\tq.exe` ይጽፋል እና ያንን ማውጫ ወደ የተጠቃሚ `PATH` ይጨምራል።

### የጫኝ አካባቢ ተለዋዋጮች

| ተለዋዋጭ | ትርጉም |
|----------|---------|
| `TQ_VERSION` | የልቀት መለያ እንደ `v0.0.1`። ነባሪ: `latest`። |
| `TQ_INSTALL_DIR` | ለባይነሪ መድረሻ ማውጫ። |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## በእጅ ማውረድ

ከ[የቅርብ ጊዜ ልቀት](https://github.com/raidkon-world/tq/releases/latest) ከOS እና CPUዎ ጋር የሚዛመድ ፋይል ያውርዱ:

| ፋይል | መድረክ |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | የምንጭ ማህደር |
| `SHA256SUMS` | የማረጋገጫ ድምሮች |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

የማረጋገጫ ድምሮችን ያረጋግጡ:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## ከምንጭ መገንባት

መስፈርቶች:

- Go 1.27 ወይም አዲስ
- `gcc` እና `make`
- በ`third_party/jq-1.8.1.tar.gz` ውስጥ የተካተቱ የjq ምንጮች

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` `libjq`ን ወደ `.deps/install` ይገነባል ከዚያ `tq`ን በCGO ይገነባል።

## መጫን ማስወገድ

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
