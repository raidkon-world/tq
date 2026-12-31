# Разработка, тесты и релизы

## Структура репозитория

```text
cmd/tq/                 Точка входа CLI
internal/cli/           Разбор флагов и выполнение
internal/format/        Преобразование JSON, TOML, YAML и CSV
internal/libjq/         Мост CGO к libjq
third_party/            Вложенные исходники jq 1.8.1
docs/<lang>/            Документация по языкам
install.sh              Установщик Unix
install.bat             Установщик Windows
```

## Сборка

```bash
make          # собрать libjq и bin/tq
make test     # модульные тесты
make cover    # тесты; ошибка, если покрытие ниже 100%
make clean
```

`internal/libjq` оборачивает `libjq`, потому что `tq` выполняет фильтры настоящим движком jq. Именно это сохраняет совместимость языка с jq 1.8.1.

## Тесты

Проект требует **100%** покрытия операторов пакетов Go:

```bash
make cover
```

CI запускает ту же цель при каждом push и pull request в `master`.

## Релизы

Процесс **Release** запускается при каждом push в `master`:

1. Читает версию из `internal/cli/help.go`.
2. Пропускает остальной процесс, если GitHub Release для этой версии уже существует.
3. Запускает тесты.
4. Собирает релизные бинарники для Linux, macOS и Windows на amd64 и arm64. Linux-бинарники собираются в Docker-контейнере Alpine и статически линкуются с musl, поэтому glibc не нужен.
5. Создаёт тег `v*` и публикует GitHub Release с файлами:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Лицензия

`tq` распространяется по **лицензии MIT**. См. [LICENSE](../../LICENSE).

`tq` включает jq 1.8.1, который также распространяется по MIT. См. [NOTICE](../../NOTICE).
