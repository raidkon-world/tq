# Использование

## Синтаксис

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Если фильтр не указан и стандартный ввод не терминал, `tq` использует `.`.

## JSON — формат по умолчанию

`tq` читает поток JSON-значений так же, как `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

Разбор JSON выполняет парсер jq, включая расширения jq вроде `NaN` и `Infinity` (оба становятся `null` после преобразования в числа IEEE, как в jq).

## TOML, YAML и CSV

Если имя файла заканчивается на `.toml`, `.yaml`, `.yml` или `.csv`, `tq` выбирает этот формат автоматически:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Для стандартного ввода укажите формат явно:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Либо используйте `--input-format json|toml|yaml|csv|auto`.

### Правила CSV

- По умолчанию первая строка считается заголовком. Каждая следующая строка становится объектом.
- `--csv-no-header` читает CSV как массив массивов.
- Поля CSV — строки. Преобразуйте их в фильтре, например через `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Значения YAML и TOML

- Документы YAML преобразуются в модель данных jq. Несколько документов YAML становятся несколькими входами jq.
- Таблицы TOML становятся объектами. Дата-время TOML становится строками RFC 3339.
- Порядок ключей объектов из TOML/YAML после преобразования не гарантируется.

## Форматы вывода

Вывод по умолчанию — JSON с отступами, если не задан `-c`.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- Для вывода TOML каждый результат должен быть объектом.
- Для вывода CSV каждый результат должен быть массивом. Массивы объектов пишут строку заголовка, если не задан `--csv-no-header`.

## Фильтры

Фильтр — программа jq. Типичные шаблоны:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Заключайте фильтр в кавычки, чтобы оболочка не раскрывала `|`, `*` и пробелы.

## Файлы и стандартный ввод

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Если файлы не указаны, `tq` читает стандартный ввод.

## Сырой текст

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Код выхода

| Код | Смысл |
|------|---------|
| 0 | Успех |
| 1 | `-e`, и последний вывод был `false` или `null` |
| 2 | Ошибка использования или системы |
| 3 | Ошибка компиляции фильтра |
| 4 | `-e`, и вывод не был получен |
| 5 | Ошибка разбора или выполнения |

`halt` и `halt_error` используют те же коды, что и jq.
