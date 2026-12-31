# Instalação

## Requisitos para binários pré-compilados

- Linux, macOS ou Windows
- amd64 ou arm64
- Não é necessário Go nem compilador C para um binário de lançamento
- Os binários de lançamento do Linux são ligados estaticamente e não precisam de glibc

## Instalar a partir do GitHub Releases

Linux e macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Prompt de comando do Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

O instalador Unix grava `tq` em `/usr/local/bin` quando esse diretório é gravável; caso contrário, em `$HOME/.local/bin`. O instalador Windows grava `%LOCALAPPDATA%\tq\tq.exe` e adiciona esse diretório ao `PATH` do usuário.

### Variáveis de ambiente do instalador

| Variável | Significado |
|----------|---------|
| `TQ_VERSION` | Etiqueta de lançamento como `v0.0.1`. Padrão: `latest`. |
| `TQ_INSTALL_DIR` | Diretório de destino do binário. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Download manual

Baixe o arquivo correspondente ao seu sistema e CPU a partir do [último lançamento](https://github.com/raidkon-world/tq/releases/latest):

| Arquivo | Plataforma |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Arquivo de código-fonte |
| `SHA256SUMS` | Somas de verificação |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Verificar somas:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Compilar a partir do código-fonte

Requisitos:

- Go 1.27 ou mais recente
- `gcc` e `make`
- As fontes do jq incluídas em `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` compila `libjq` em `.deps/install` e depois compila `tq` com CGO.

## Desinstalar

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
