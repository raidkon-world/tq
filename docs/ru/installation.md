# Установка

## Требования для готовых бинарников

- Linux, macOS или Windows
- amd64 или arm64
- Для релизного бинарника не нужны Go и компилятор C
- Linux-бинарники релиза статически слинкованы и не требуют glibc

## Установка из GitHub Releases

Linux и macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Командная строка Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Установщик Unix записывает `tq` в `/usr/local/bin`, если каталог доступен для записи, иначе в `$HOME/.local/bin`. Установщик Windows записывает `%LOCALAPPDATA%\tq\tq.exe` и добавляет этот каталог в пользовательский `PATH`.

### Переменные окружения установщика

| Переменная | Смысл |
|----------|---------|
| `TQ_VERSION` | Тег релиза, например `v0.0.1`. По умолчанию: `latest`. |
| `TQ_INSTALL_DIR` | Каталог назначения для бинарника. |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## Ручная загрузка

Скачайте файл, соответствующий вашей ОС и процессору, со страницы [последнего релиза](https://github.com/raidkon-world/tq/releases/latest):

| Файл | Платформа |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | Архив исходников |
| `SHA256SUMS` | Контрольные суммы |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

Проверка контрольных сумм:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## Сборка из исходников

Требования:

- Go 1.27 или новее
- `gcc` и `make`
- Вложенные исходники jq в `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` собирает `libjq` в `.deps/install`, затем собирает `tq` с CGO.

## Удаление

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
