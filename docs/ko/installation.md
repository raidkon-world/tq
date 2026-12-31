# 설치

## 미리 빌드된 바이너리 요구 사항

- Linux, macOS 또는 Windows
- amd64 또는 arm64
- 릴리스 바이너리에는 Go나 C 컴파일러가 필요하지 않습니다
- Linux 릴리스 바이너리는 정적 링크되며 glibc가 필요하지 않습니다

## GitHub Releases에서 설치

Linux 및 macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows 명령 프롬프트:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix 설치 프로그램은 `/usr/local/bin`에 쓸 수 있으면 그 디렉터리에 `tq`를 두고, 그렇지 않으면 `$HOME/.local/bin`에 둡니다. Windows 설치 프로그램은 `%LOCALAPPDATA%\tq\tq.exe`에 쓰고 그 디렉터리를 사용자 `PATH`에 추가합니다.

### 설치 프로그램 환경 변수

| 변수 | 의미 |
|----------|---------|
| `TQ_VERSION` | `v0.0.1`과 같은 릴리스 태그. 기본값: `latest`. |
| `TQ_INSTALL_DIR` | 바이너리의 대상 디렉터리. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## 수동 다운로드

[최신 릴리스](https://github.com/raidkon-world/tq/releases/latest)에서 OS와 CPU에 맞는 파일을 받으십시오:

| 파일 | 플랫폼 |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | 소스 아카이브 |
| `SHA256SUMS` | 체크섬 |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

체크섬 확인:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## 소스에서 빌드

요구 사항:

- Go 1.27 이상
- `gcc` 및 `make`
- `third_party/jq-1.8.1.tar.gz`에 포함된 jq 소스

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make`는 `libjq`를 `.deps/install`에 빌드한 뒤 CGO로 `tq`를 빌드합니다.

## 제거

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
