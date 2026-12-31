# Shigarwa

## Buƙatun binary da aka riga aka gina

- Linux, macOS, ko Windows
- amd64 ko arm64
- Ba a buƙatar Go ko mai tarawa na C don binary na fitarwa
- Binary na Linux na fitarwa an haɗa su static kuma ba sa buƙatar glibc

## Shigar daga GitHub Releases

Linux da macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows Command Prompt:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Mai shigar Unix yana rubuta `tq` zuwa `/usr/local/bin` idan wannan kundin yana iya rubutu, in ba haka ba zuwa `$HOME/.local/bin`. Mai shigar Windows yana rubuta `%LOCALAPPDATA%\tq\tq.exe` kuma yana ƙara wannan kundin zuwa `PATH` na mai amfani.

### Masu canjin yanayi na mai shigarwa

| Mai canji | Ma'ana |
|----------|---------|
| `TQ_VERSION` | Alamar fitarwa kamar `v0.0.1`. Tsoho: `latest`. |
| `TQ_INSTALL_DIR` | Kundin makoma na binary. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Zazzagewa da hannu

Zazzage fayil ɗin da ya dace da OS da CPU ɗinku daga [sabon fitarwa](https://github.com/raidkon-world/tq/releases/latest):

| Fayil | Dandali |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Tarin tushe |
| `SHA256SUMS` | Jimillar dubawa |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Tabbatar da jimillar dubawa:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Gina daga tushe

Buƙatu:

- Go 1.27 ko sabo
- `gcc` da `make`
- Tushen jq da aka haɗa a `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` yana gina `libjq` zuwa `.deps/install` sannan yana gina `tq` da CGO.

## Cire shigarwa

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
