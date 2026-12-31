# Cài đặt

## Yêu cầu đối với tệp nhị phân dựng sẵn

- Linux, macOS hoặc Windows
- amd64 hoặc arm64
- Không cần Go hay trình biên dịch C cho tệp nhị phân phát hành
- Tệp nhị phân phát hành Linux được liên kết tĩnh và không cần glibc

## Cài từ GitHub Releases

Linux và macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Dấu nhắc lệnh Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Trình cài Unix ghi `tq` vào `/usr/local/bin` khi thư mục đó ghi được, nếu không thì vào `$HOME/.local/bin`. Trình cài Windows ghi `%LOCALAPPDATA%\tq\tq.exe` và thêm thư mục đó vào `PATH` của người dùng.

### Biến môi trường của trình cài

| Biến | Ý nghĩa |
|----------|---------|
| `TQ_VERSION` | Thẻ phát hành như `v0.0.1`. Mặc định: `latest`. |
| `TQ_INSTALL_DIR` | Thư mục đích cho tệp nhị phân. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Tải thủ công

Tải tệp khớp hệ điều hành và CPU của bạn từ [bản phát hành mới nhất](https://github.com/raidkon-world/tq/releases/latest):

| Tệp | Nền tảng |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Kho lưu trữ mã nguồn |
| `SHA256SUMS` | Tổng kiểm |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Xác minh tổng kiểm:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Dựng từ mã nguồn

Yêu cầu:

- Go 1.27 trở lên
- `gcc` và `make`
- Mã nguồn jq đi kèm trong `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` dựng `libjq` vào `.deps/install` rồi dựng `tq` với CGO.

## Gỡ cài đặt

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
