# 安裝

## 預先編譯二進位檔嘅要求

- Linux、macOS 或 Windows
- amd64 或 arm64
- 用發佈版二進位檔唔使 Go 或者 C 編譯器
- Linux 發佈版二進位檔係靜態連結，唔使 glibc

## 由 GitHub Releases 安裝

Linux 同 macOS：

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows 命令提示字元：

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix 安裝程式喺 `/usr/local/bin` 可以寫入時會將 `tq` 寫入嗰度，否則寫入 `$HOME/.local/bin`。Windows 安裝程式會寫入 `%LOCALAPPDATA%\tq\tq.exe`，並將嗰個目錄加入使用者 `PATH`。

### 安裝程式環境變數

| 變數 | 意思 |
|----------|---------|
| `TQ_VERSION` | 發佈標籤，例如 `v0.0.1`。預設：`latest`。 |
| `TQ_INSTALL_DIR` | 二進位檔嘅目標目錄。 |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## 手動下載

由[最新發佈](https://github.com/raidkon-world/tq/releases/latest)下載同你作業系統同 CPU 相符嘅檔案：

| 檔案 | 平台 |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | 原始碼壓縮檔 |
| `SHA256SUMS` | 校驗和 |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

校驗和驗證：

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## 由原始碼建置

要求：

- Go 1.27 或更新版本
- `gcc` 同 `make`
- `third_party/jq-1.8.1.tar.gz` 入面嘅內建 jq 原始碼

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` 會將 `libjq` 建置到 `.deps/install`，然後用 CGO 建置 `tq`。

## 解除安裝

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
