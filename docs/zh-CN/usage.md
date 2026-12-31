# 用法

## 概要

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

如果未给出过滤器且标准输入不是终端，`tq` 使用 `.`。

## JSON 是默认格式

`tq` 像 `jq` 一样读取 JSON 值流：

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON 解析使用 jq 解析器，包括 `NaN` 和 `Infinity` 等 jq 扩展（转换为 IEEE 数字后二者都变为 `null`，与 jq 一致）。

JSON 输入也可以包含 JSONC 注释（`//` 和 `/* */`）。诸如 `"http://example.com"` 的字符串保持不变。当 JSON 输出保留原始文档时，这些注释会被保留：

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML 和 CSV

当文件名以 `.toml`、`.yaml`、`.yml` 或 `.csv` 结尾时，`tq` 会自动选择该格式：

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

对于标准输入，请显式指定格式：

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

或使用 `--input-format json|toml|yaml|csv|auto`。

### CSV 规则

- 默认将第一行视为表头。其后每一行成为一个对象。
- `--csv-no-header` 将 CSV 读作数组的数组。
- CSV 字段是字符串。请在过滤器中转换，例如使用 `tonumber`。

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML 与 TOML 值

- YAML 文档会转换为 jq 数据模型。多个 YAML 文档会成为多个 jq 输入。
- TOML 表会成为对象。TOML 日期时间会成为 RFC 3339 字符串。
- 当输出仍为相同的 TOML 或 YAML 格式时，`tq` 会重写原始文档并保留注释。

## 输出格式

默认输出是带缩进的 JSON，除非设置了 `-c`。

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML 输出要求每个结果都是对象。
- CSV 输出要求每个结果都是数组。对象数组会写入表头行，除非设置了 `--csv-no-header`。
- 相同格式的 TOML 和 YAML 输出会保留输入文档中的注释。
- 将 JSON 重写为 JSON 时会保留 JSONC 注释。`-c` 仍会写出不含注释的紧凑 JSON。

## 就地编辑

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` 先通过临时文件写入每个文件，然后替换原文件。如果过滤器失败，原文件保持不变。使用 `-i` 时，默认输出格式跟随文件格式，因此 `.json` 文件仍为 JSON，`.toml` 文件仍为 TOML。

## 过滤器

过滤器是一段 jq 程序。常见写法：

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

请给过滤器加引号，以免 shell 展开 `|`、`*` 或空格。

## 文件与标准输入

```bash
tq -c . a.json b.json
tq -c . *.toml
```

如果未给出文件，`tq` 读取标准输入。

## 原始文本

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## 退出状态

| 代码 | 含义 |
|------|---------|
| 0 | 成功 |
| 1 | 使用了 `-e`，且最后一次输出为 `false` 或 `null` |
| 2 | 用法或系统错误 |
| 3 | 过滤器编译错误 |
| 4 | 使用了 `-e`，且没有产生输出 |
| 5 | 解析或运行时错误 |

`halt` 和 `halt_error` 使用与 jq 相同的代码。
