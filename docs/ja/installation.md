# インストール

## ビルド済みバイナリの要件

- Linux、macOS、または Windows
- amd64 または arm64
- リリースバイナリには Go も C コンパイラも不要です
- Linux のリリースバイナリは静的リンクで、glibc は不要です

## GitHub Releases からのインストール

Linux と macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows コマンドプロンプト:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix インストーラは `/usr/local/bin` が書き込み可能な場合はそこに `tq` を置き、そうでなければ `$HOME/.local/bin` に置きます。Windows インストーラは `%LOCALAPPDATA%\tq\tq.exe` に書き込み、そのディレクトリをユーザーの `PATH` に追加します。

### インストーラの環境変数

| 変数 | 意味 |
|----------|---------|
| `TQ_VERSION` | `v0.0.1` のようなリリースタグ。既定: `latest`。 |
| `TQ_INSTALL_DIR` | バイナリの配置先ディレクトリ。 |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## 手動ダウンロード

[最新リリース](https://github.com/raidkon-world/tq/releases/latest) から OS と CPU に合うファイルをダウンロードしてください:

| ファイル | プラットフォーム |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | ソースアーカイブ |
| `SHA256SUMS` | チェックサム |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

チェックサムの検証:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## ソースからビルド

要件:

- Go 1.27 以降
- `gcc` および `make`
- `third_party/jq-1.8.1.tar.gz` に含まれる jq ソース

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` は `libjq` を `.deps/install` にビルドし、続けて CGO で `tq` をビルドします。

## アンインストール

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
