# tq 文档

`tq` 是一只风格像 [`jq`](https://jqlang.org/) 个命令行处理器。伊会对结构化输入应用 **jq 1.8.1** 过滤器，并且拿结果写到标准输出。

搭 `jq` 勿一样，`tq` 好读 **JSON、TOML、YAML 搭 CSV**。过滤器语言、选项搭退出码跟牢 jq 1.8.1。引擎是真正个 `libjq` 库，所以模块、`inputs`、`halt_error`、`--stream` 搭其他 jq 功能个行为搭 `jq` 一样。

## 目录

1. [安装](installation.md)
2. [用法](usage.md)
3. [命令行参考](cli.md)
4. [开发、测试与发布](development.md)

## tq 做啥

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- 默认输入是 JSON，搭 `jq` 一样。
- 以 `.toml`、`.yaml`、`.yml` 或者 `.csv` 结尾个文件会自动识别。
- 默认输出是 JSON。YAML、TOML 搭 CSV 输出好通过选项用。
- JSON 输入接受 JSONC 注释（`//` 搭 `/* */`）。同样格式个 JSONC/TOML/YAML 输出会保留注释。`-i` 会就地编辑文件。
- 过滤器语言是 jq。语言本身请看 [jq 手册](https://jqlang.org/manual/)。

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

全部译本请看[文档索引](../README.md)。
