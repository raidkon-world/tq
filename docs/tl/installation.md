# Pag-install

## Mga kinakailangan para sa prebuilt na binary

- Linux, macOS, o Windows
- amd64 o arm64
- Hindi kailangan ang Go o C compiler para sa release binary
- Ang Linux release binaries ay statically linked at hindi kailangan ng glibc

## I-install mula sa GitHub Releases

Linux at macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows Command Prompt:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Isinusulat ng Unix installer ang `tq` sa `/usr/local/bin` kapag naisusulat ang directory na iyon, kung hindi ay sa `$HOME/.local/bin`. Isinusulat ng Windows installer ang `%LOCALAPPDATA%\tq\tq.exe` at idinaragdag ang directory na iyon sa `PATH` ng user.

### Mga environment variable ng installer

| Variable | Kahulugan |
|----------|---------|
| `TQ_VERSION` | Release tag gaya ng `v0.0.1`. Default: `latest`. |
| `TQ_INSTALL_DIR` | Directory na patutunguhan ng binary. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Manu-manong pag-download

I-download ang file na tumutugma sa OS at CPU mo mula sa [pinakabagong release](https://github.com/raidkon-world/tq/releases/latest):

| File | Platform |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Archive ng source |
| `SHA256SUMS` | Mga checksum |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

I-verify ang mga checksum:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## I-build mula sa source

Mga kinakailangan:

- Go 1.27 o mas bago
- `gcc` at `make`
- Ang kasamang source ng jq sa `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

Binubuo ng `make` ang `libjq` sa `.deps/install` at pagkatapos ay binubuo ang `tq` gamit ang CGO.

## I-uninstall

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
