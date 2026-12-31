# tq 文档

`tq` 是一款风格类似 [`jq`](https://jqlang.org/) 的命令行处理器。它对结构化输入应用 **jq 1.8.1** 过滤器，并将结果写到标准输出。

与 `jq` 不同，`tq` 可以读取 **JSON、TOML、YAML 和 CSV**。过滤器语言、选项和退出码遵循 jq 1.8.1。引擎是真正的 `libjq` 库，因此模块、`inputs`、`halt_error`、`--stream` 以及其他 jq 功能的行为与 `jq` 相同。

## 目录

1. [安装](installation.md)
2. [用法](usage.md)
3. [命令行参考](cli.md)
4. [开发、测试与发布](development.md)

## tq 做什么

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- 默认输入是 JSON，与 `jq` 相同。
- 以 `.toml`、`.yaml`、`.yml` 或 `.csv` 结尾的文件会被自动识别。
- 默认输出是 JSON。可通过选项输出 YAML、TOML 和 CSV。
- JSON 输入接受 JSONC 注释（`//` 和 `/* */`）。相同格式的 JSONC/TOML/YAML 输出会保留注释。`-i` 会就地编辑文件。
- 过滤器语言是 jq。语言本身见 [jq 手册](https://jqlang.org/manual/)。

## 快速示例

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

## 项目信息

| 项目 | 值 |
|------|--------|
| 语言 | Go 1.27+ with CGO |
| jq 引擎 | libjq 1.8.1 |
| 输入格式 | JSON, TOML, YAML, CSV |
| 输出格式 | JSON (默认), TOML, YAML, CSV |
| 许可证 | MIT |
| 仓库 | https://github.com/raidkon-world/tq |

## 其他语言

所有译本见[文档索引](../README.md)。
