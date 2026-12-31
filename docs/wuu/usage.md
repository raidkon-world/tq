# 用法

## 概要

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

如果呒没畀过滤器，并且标准输入勿是终端，`tq` 用 `.`。

## JSON 是默认格式

`tq` 像 `jq` 一样读 JSON 值流：

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON 解析用 jq 解析器，包括 `NaN` 搭 `Infinity` 箇种 jq 扩展（转换成 IEEE 数字之后两家头侪变成 `null`，搭 jq 一致）。

JSON 输入也可以有 JSONC 注释（`//` 搭 `/* */`）。像 `"http://example.com"` 箇种字符串勿会变。当 JSON 输出保留原文件个辰光，箇星注释会留牢：

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML 搭 CSV

当文件名以 `.toml`、`.yaml`、`.yml` 或者 `.csv` 结尾个辰光，`tq` 会自动拣箇只格式：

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

或者用 `--input-format json|toml|yaml|csv|auto`。

### CSV 规则

- 默认拿第一行当表头。后头每一行变成一只对象。
- `--csv-no-header` 拿 CSV 读成数组个数组。
- CSV 字段是字符串。请勒过滤器里向转换，比方用 `tonumber`。

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML 与 TOML 值

- YAML 文档会转换成 jq 数据模型。多份 YAML 文档会变成多个 jq 输入。
- TOML 表会变成对象。TOML 日期时间会变成 RFC 3339 字符串。
- 输出仍旧是同样个 TOML 或者 YAML 格式个辰光，`tq` 会重写原文件并且保留注释。

## 输出格式

默认输出是有缩进个 JSON，除非设仔 `-c`。

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML 输出要求每个结果侪是对象。
- CSV 输出要求每个结果侪是数组。对象数组会写表头行，除非设仔 `--csv-no-header`。
- 同样格式个 TOML 搭 YAML 输出会保留输入文件里向个注释。
- JSON 重新写成 JSON 个辰光会保留 JSONC 注释。`-c` 仍旧写呒没注释个紧凑 JSON。

## 就地编辑

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` 先通过临时文件写每个文件，然后再替换原文件。过滤器失败个辰光，原文件勿会变。用 `-i` 个辰光，默认输出格式跟着文件格式，所以 `.json` 文件仍旧是 JSON，`.toml` 文件仍旧是 TOML。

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

请拿过滤器加引号，免得 shell 展开 `|`、`*` 或者空格。

## 文件与标准输入

```bash
tq -c . a.json b.json
tq -c . *.toml
```

如果呒没畀文件，`tq` 读标准输入。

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
| 1 | 用仔 `-e`，并且最后一次输出是 `false` 或者 `null` |
| 2 | 用法或系统错误 |
| 3 | 过滤器编译错误 |
| 4 | 用仔 `-e`，并且呒没产生输出 |
| 5 | 解析或运行时错误 |

`halt` 搭 `halt_error` 用搭 jq 一样个代码。
