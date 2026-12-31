# 命令行参考

`tq --help` 打印完整选项清单。选项搭 jq 1.8.1 一致，另外有格式选项。

## 与 jq 兼容的选项

| 选项 | 说明 |
|--------|-------------|
| `-n`, `--null-input` | 将 `null` 作为唯一输入值。 |
| `-R`, `--raw-input` | 将每一输入行读作字符串。 |
| `-s`, `--slurp` | 将所有输入读入一个数组。 |
| `-c`, `--compact-output` | 输出紧凑 JSON，而勿是有缩进个 JSON。 |
| `-r`, `--raw-output` | 写出字符串个辰光勿加引号。 |
| `--raw-output0` | 类似 `-r`，并在每个值后以 NUL 结束。 |
| `-j`, `--join-output` | 类似 `-r`，每个值后头勿加换行。 |
| `-a`, `--ascii-output` | 转义非 ASCII 字符。 |
| `-S`, `--sort-keys` | 输出时对对象键排序。 |
| `-C`, `--color-output` | 就算勿是终端也帮 JSON 上色。 |
| `-M`, `--monochrome-output` | 禁用颜色。 |
| `--tab` | 用制表符缩进。 |
| `--indent n` | 用 `n` 个空格缩进（`-1` 表示制表符，最大为 `7`）。 |
| `--unbuffered` | 每输出一个值后刷新。 |
| `--stream` | 以流式方式解析输入。 |
| `--stream-errors` | 类似 `--stream`，并将解析错误报告为数组。 |
| `--seq` | 使用 `application/json-seq`（以 RS 分隔的 JSON）。 |
| `-f`, `--from-file` | 从文件读取过滤器。 |
| `-L`, `--library-path dir` | 在目录 `dir` 中搜索模块。 |
| `--arg name value` | 将 `$name` 绑定为字符串。 |
| `--argjson name value` | 将 `$name` 绑定为 JSON 值。 |
| `--slurpfile name file` | 将 `$name` 绑定为来自 `file` 的 JSON 值数组。 |
| `--rawfile name file` | 将 `$name` 绑定为 `file` 的原始内容。 |
| `--args` | 其余参数成为 `$ARGS.positional` 字符串。 |
| `--jsonargs` | 其余参数成为 `$ARGS.positional` JSON 值。 |
| `-e`, `--exit-status` | 根据最后一个输出值设置退出码。 |
| `-b`, `--binary` | 为兼容 jq 而接受。 |
| `-V`, `--version` | 打印版本。 |
| `--build-configuration` | 打印构建信息。 |
| `-h`, `--help` | 打印帮助。 |
| `--` | 停止解析选项。 |
| `--run-tests [file]` | 运行 jq 测试套件格式。 |

命名参数也好通过 `$ARGS.named` 用。位置参数是 `$ARGS.positional`。

## tq 格式选项

| 选项 | 说明 |
|--------|-------------|
| `--input-format f` | `json`、`toml`、`yaml`、`csv` 或者 `auto`（默认）。 |
| `--output-format f` | `json`（默认）、`toml`、`yaml` 或者 `csv`。 |
| `--toml-input` | 等同于 `--input-format toml`. |
| `--yaml-input` | 等同于 `--input-format yaml`. |
| `--csv-input` | 等同于 `--input-format csv`. |
| `--toml-output` | 等同于 `--output-format toml`. |
| `--yaml-output` | 等同于 `--output-format yaml`. |
| `--csv-output` | 等同于 `--output-format csv`. |
| `--csv-no-header` | 拿 CSV 当数组而勿是对象。 |
| `-i`, `--in-place` | 重写输入文件。同样格式个 JSONC/TOML/YAML 输出会保留注释。 |

## 环境

| 变量 | 含义 |
|----------|---------|
| `JQ_COLORS` | libjq 使用的配色，格式与 jq 相同。 |
| `NO_COLOR` | 如果已经设仔并且勿是空，就停用颜色，除非畀仔 `-C`。 |

## 版本

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
