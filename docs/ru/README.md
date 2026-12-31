# Документация tq

`tq` — консольный процессор в духе [`jq`](https://jqlang.org/). Он применяет фильтр **jq 1.8.1** к структурированному вводу и пишет результат в стандартный вывод.

В отличие от `jq`, `tq` читает **JSON, TOML, YAML и CSV**. Язык фильтров, флаги и коды выхода соответствуют jq 1.8.1. Движок — настоящая библиотека `libjq`, поэтому модули, `inputs`, `halt_error`, `--stream` и другие возможности jq работают так же, как в `jq`.

## Содержание

1. [Установка](installation.md)
2. [Использование](usage.md)
3. [Справочник командной строки](cli.md)
4. [Разработка, тесты и релизы](development.md)

## Что делает tq

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Ввод по умолчанию — JSON, как у `jq`.
- Файлы с расширениями `.toml`, `.yaml`, `.yml` или `.csv` распознаются автоматически.
- Вывод по умолчанию — JSON. Вывод YAML, TOML и CSV включается флагами.
- Ввод JSON принимает комментарии JSONC (`//` и `/* */`). Вывод JSONC/TOML/YAML в том же формате сохраняет комментарии. `-i` правит файлы на месте.
- Язык фильтров — jq. Сам язык описан в [руководстве jq](https://jqlang.org/manual/).

## Краткие примеры

```bash
echo '[3, 1, 4, 1, 5]' | tq -c 'map(select(. > 2))'
# [3,4,5]

tq -c '.name' config.toml
tq -c '.database.host' values.yaml
tq -c 'map(.price | tonumber) | add' prices.csv

tq --yaml-input --yaml-output '.items[]' < data.yaml
tq --toml-input '.database.host' config.toml
tq --csv-input -c 'map(.price | tonumber) | add' prices.csv
```

## Сведения о проекте

| Параметр | Значение |
|------|--------|
| Язык | Go 1.27+ with CGO |
| Движок jq | libjq 1.8.1 |
| Форматы ввода | JSON, TOML, YAML, CSV |
| Форматы вывода | JSON (по умолчанию), TOML, YAML, CSV |
| Лицензия | MIT |
| Репозиторий | https://github.com/raidkon-world/tq |

## Другие языки

Все переводы перечислены в [оглавлении документации](../README.md).
