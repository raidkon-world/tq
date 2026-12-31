# Kurulum

## Hazır ikililer için gereksinimler

- Linux, macOS veya Windows
- amd64 veya arm64
- Sürüm ikilisi için Go veya C derleyicisi gerekmez
- Linux sürüm ikilileri statik bağlanır ve glibc gerektirmez

## GitHub Releases’ten kurulum

Linux ve macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows Komut İstemi:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix yükleyicisi, dizin yazılabilirse `tq` dosyasını `/usr/local/bin` içine, aksi halde `$HOME/.local/bin` içine yazar. Windows yükleyicisi `%LOCALAPPDATA%\tq\tq.exe` yazar ve bu dizini kullanıcı `PATH` değerine ekler.

### Yükleyici ortam değişkenleri

| Değişken | Anlam |
|----------|---------|
| `TQ_VERSION` | `v0.0.1` gibi sürüm etiketi. Varsayılan: `latest`. |
| `TQ_INSTALL_DIR` | İkili için hedef dizin. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Elle indirme

İşletim sisteminiz ve işlemcinizle eşleşen dosyayı [en son sürümden](https://github.com/raidkon-world/tq/releases/latest) indirin:

| Dosya | Platform |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Kaynak arşivi |
| `SHA256SUMS` | Sağlama toplamları |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Sağlama toplamlarını doğrulayın:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Kaynaktan derleme

Gereksinimler:

- Go 1.27 veya daha yenisi
- `gcc` ve `make`
- `third_party/jq-1.8.1.tar.gz` içindeki gömülü jq kaynakları

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make`, `libjq` kitaplığını `.deps/install` içine derler, ardından `tq` uygulamasını CGO ile derler.

## Kaldırma

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
