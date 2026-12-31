# Instalación

## Requisitos para binarios precompilados

- Linux, macOS o Windows
- amd64 o arm64
- No se necesita Go ni un compilador de C para un binario de publicación
- Los binarios de publicación de Linux están enlazados estáticamente y no requieren glibc

## Instalar desde GitHub Releases

Linux y macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Símbolo del sistema de Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

El instalador de Unix escribe `tq` en `/usr/local/bin` cuando ese directorio es escribible; si no, en `$HOME/.local/bin`. El instalador de Windows escribe `%LOCALAPPDATA%\tq\tq.exe` y añade ese directorio al `PATH` del usuario.

### Variables de entorno del instalador

| Variable | Significado |
|----------|---------|
| `TQ_VERSION` | Etiqueta de publicación como `v0.0.1`. Predeterminado: `latest`. |
| `TQ_INSTALL_DIR` | Directorio de destino del binario. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Descarga manual

Descargue el archivo que coincida con su sistema y CPU desde la [última publicación](https://github.com/raidkon-world/tq/releases/latest):

| Archivo | Plataforma |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Archivo de código fuente |
| `SHA256SUMS` | Sumas de verificación |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Verificar sumas:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Compilar desde el código fuente

Requisitos:

- Go 1.27 o posterior
- `gcc` y `make`
- Las fuentes de jq incluidas en `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` compila `libjq` en `.deps/install` y luego compila `tq` con CGO.

## Desinstalar

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
