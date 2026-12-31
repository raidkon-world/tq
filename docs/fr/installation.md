# Installation

## Prérequis pour les binaires précompilés

- Linux, macOS ou Windows
- amd64 ou arm64
- Aucun compilateur Go ou C n’est requis pour un binaire de publication
- Les binaires de publication Linux sont liés statiquement et n’ont pas besoin de glibc

## Installation depuis GitHub Releases

Linux et macOS :

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Invite de commandes Windows :

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

L’installateur Unix écrit `tq` dans `/usr/local/bin` lorsque ce répertoire est accessible en écriture, sinon dans `$HOME/.local/bin`. L’installateur Windows écrit `%LOCALAPPDATA%\tq\tq.exe` et ajoute ce répertoire au `PATH` de l’utilisateur.

### Variables d’environnement de l’installateur

| Variable | Signification |
|----------|---------|
| `TQ_VERSION` | Étiquette de publication telle que `v0.0.1`. Par défaut : `latest`. |
| `TQ_INSTALL_DIR` | Répertoire de destination du binaire. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Téléchargement manuel

Téléchargez le fichier correspondant à votre système et à votre processeur depuis la [dernière publication](https://github.com/raidkon-world/tq/releases/latest) :

| Fichier | Plateforme |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Archive des sources |
| `SHA256SUMS` | Sommes de contrôle |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Vérifier les sommes :

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Compiler depuis les sources

Prérequis :

- Go 1.27 ou plus récent
- `gcc` et `make`
- Les sources jq fournies dans `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` compile `libjq` dans `.deps/install`, puis compile `tq` avec CGO.

## Désinstallation

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
