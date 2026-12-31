# Installation

## Voraussetzungen für fertige Binärdateien

- Linux, macOS oder Windows
- amd64 oder arm64
- Für eine Release-Binärdatei sind weder Go noch ein C-Compiler nötig
- Linux-Release-Binärdateien sind statisch gelinkt und benötigen kein glibc

## Installation aus GitHub Releases

Linux und macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows-Eingabeaufforderung:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Der Unix-Installer schreibt `tq` nach `/usr/local/bin`, wenn dieses Verzeichnis beschreibbar ist, sonst nach `$HOME/.local/bin`. Der Windows-Installer schreibt `%LOCALAPPDATA%\tq\tq.exe` und fügt dieses Verzeichnis dem Benutzer-`PATH` hinzu.

### Umgebungsvariablen des Installers

| Variable | Bedeutung |
|----------|---------|
| `TQ_VERSION` | Release-Tag wie `v0.0.1`. Standard: `latest`. |
| `TQ_INSTALL_DIR` | Zielverzeichnis für die Binärdatei. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Manueller Download

Laden Sie die Datei für Ihr Betriebssystem und Ihre CPU vom [neuesten Release](https://github.com/raidkon-world/tq/releases/latest) herunter:

| Datei | Plattform |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Quellarchiv |
| `SHA256SUMS` | Prüfsummen |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Prüfsummen prüfen:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Aus dem Quellcode bauen

Voraussetzungen:

- Go 1.27 oder neuer
- `gcc` und `make`
- Die mitgelieferten jq-Quellen in `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` baut `libjq` nach `.deps/install` und baut danach `tq` mit CGO.

## Deinstallation

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
