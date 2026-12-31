# Pemasangan

## Persyaratan untuk biner siap pakai

- Linux, macOS, atau Windows
- amd64 atau arm64
- Go atau kompiler C tidak diperlukan untuk biner rilis
- Biner rilis Linux ditautkan secara statis dan tidak memerlukan glibc

## Pasang dari GitHub Releases

Linux dan macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Prompt Perintah Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Pemasang Unix menulis `tq` ke `/usr/local/bin` jika direktori itu dapat ditulis, jika tidak ke `$HOME/.local/bin`. Pemasang Windows menulis `%LOCALAPPDATA%\tq\tq.exe` dan menambahkan direktori itu ke `PATH` pengguna.

### Variabel lingkungan pemasang

| Variabel | Arti |
|----------|---------|
| `TQ_VERSION` | Tag rilis seperti `v0.0.1`. Bawaan: `latest`. |
| `TQ_INSTALL_DIR` | Direktori tujuan untuk biner. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Unduhan manual

Unduh berkas yang sesuai dengan OS dan CPU Anda dari [rilis terbaru](https://github.com/raidkon-world/tq/releases/latest):

| Berkas | Platform |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Arsip sumber |
| `SHA256SUMS` | Checksum |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Verifikasi checksum:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Bangun dari sumber

Persyaratan:

- Go 1.27 atau lebih baru
- `gcc` dan `make`
- Sumber jq yang disertakan di `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` membangun `libjq` ke `.deps/install` lalu membangun `tq` dengan CGO.

## Copot pemasangan

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
