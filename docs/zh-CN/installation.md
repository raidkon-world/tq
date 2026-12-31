# 安装

## 预编译二进制的要求

- Linux、macOS 或 Windows
- amd64 或 arm64
- 使用发布版二进制不需要 Go 或 C 编译器
- Linux 发布版二进制为静态链接，不需要 glibc

## 从 GitHub Releases 安装

Linux 和 macOS：

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows 命令提示符：

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix 安装程序在 `/usr/local/bin` 可写时将 `tq` 写入该目录，否则写入 `$HOME/.local/bin`。Windows 安装程序写入 `%LOCALAPPDATA%\tq\tq.exe`，并将该目录加入用户 `PATH`。

### 安装程序环境变量

| 变量 | 含义 |
|----------|---------|
| `TQ_VERSION` | 发布标签，例如 `v0.0.1`。默认：`latest`。 |
| `TQ_INSTALL_DIR` | 二进制文件的目标目录。 |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## 手动下载

从[最新发布](https://github.com/raidkon-world/tq/releases/latest)下载与你的操作系统和 CPU 匹配的文件：

| 文件 | 平台 |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | 源码压缩包 |
| `SHA256SUMS` | 校验和 |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

校验和验证：

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## 从源码构建

要求：

- Go 1.27 或更新版本
- `gcc` 和 `make`
- `third_party/jq-1.8.1.tar.gz` 中的内置 jq 源码

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` 将 `libjq` 构建到 `.deps/install`，然后用 CGO 构建 `tq`。

## 卸载

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
