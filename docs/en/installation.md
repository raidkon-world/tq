# Installation

## Requirements for prebuilt binaries

- Linux, macOS, or Windows
- amd64 or arm64
- No Go or C compiler is required for a release binary
- Linux release binaries are statically linked and do not require glibc

## Install from GitHub Releases

Linux and macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows Command Prompt:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

The Unix installer writes `tq` to `/usr/local/bin` when that directory is writable, otherwise to `$HOME/.local/bin`. The Windows installer writes `%LOCALAPPDATA%\tq\tq.exe` and adds that directory to the user `PATH`.

### Installer environment variables

| Variable | Meaning |
|----------|---------|
| `TQ_VERSION` | Release tag such as `v0.0.1`. Default: `latest`. |
| `TQ_INSTALL_DIR` | Destination directory for the binary. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Manual download

Download the asset that matches your OS and CPU from the [latest release](https://github.com/raidkon-world/tq/releases/latest):

| File | Platform |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Source archive |
| `SHA256SUMS` | Checksums |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Verify checksums:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Build from source

Requirements:

- Go 1.27 or newer
- `gcc` and `make`
- The vendored jq sources in `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` builds `libjq` into `.deps/install` and then builds `tq` with CGO.

## Uninstall

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
