# Usakinishaji

## Mahitaji ya binary zilizojengwa tayari

- Linux, macOS, au Windows
- amd64 au arm64
- Go au mkusanyaji wa C hauhitajiki kwa binary ya toleo
- Binary za toleo za Linux zimeunganishwa static na hazihitaji glibc

## Sakinisha kutoka GitHub Releases

Linux na macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Kidokezo cha amri cha Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Kisakinishi cha Unix huandika `tq` kwenye `/usr/local/bin` wakati saraka hiyo inaweza kuandikwa, vinginevyo kwenye `$HOME/.local/bin`. Kisakinishi cha Windows huandika `%LOCALAPPDATA%\tq\tq.exe` na kuongeza saraka hiyo kwenye `PATH` ya mtumiaji.

### Vigezo vya mazingira vya kisakinishi

| Kigezo | Maana |
|----------|---------|
| `TQ_VERSION` | Lebo ya toleo kama `v0.0.1`. Chaguomsingi: `latest`. |
| `TQ_INSTALL_DIR` | Saraka lengwa ya binary. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Upakuaji wa mkono

Pakua faili inayolingana na OS na CPU yako kutoka [toleo la hivi karibuni](https://github.com/raidkon-world/tq/releases/latest):

| Faili | Jukwaa |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Kumbukumbu ya chanzo |
| `SHA256SUMS` | Hundi |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Thibitisha hundi:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Jenga kutoka chanzo

Mahitaji:

- Go 1.27 au mpya zaidi
- `gcc` na `make`
- Chanzo cha jq kilichojumuishwa katika `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` hujenga `libjq` kwenye `.deps/install` kisha hujenga `tq` kwa CGO.

## Ondoa usakinishaji

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
