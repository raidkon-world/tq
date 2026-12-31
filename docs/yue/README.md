# tq 文件

`tq` 係一個好似 [`jq`](https://jqlang.org/) 咁嘅命令列處理器。佢會對結構化輸入套用 **jq 1.8.1** 過濾器，並將結果寫去標準輸出。

同 `jq` 唔同，`tq` 可以讀 **JSON、TOML、YAML 同 CSV**。過濾器語言、選項同結束碼跟 jq 1.8.1。引擎係真正嘅 `libjq` 庫，所以模組、`inputs`、`halt_error`、`--stream` 同其他 jq 功能嘅行為同 `jq` 一樣。

## 目錄

1. [安裝](installation.md)
2. [用法](usage.md)
3. [命令列參考](cli.md)
4. [開發、測試同發佈](development.md)

## tq 做啲咩

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- 預設輸入係 JSON，同 `jq` 一樣。
- 以 `.toml`、`.yaml`、`.yml` 或 `.csv` 結尾嘅檔案會自動辨識。
- 預設輸出係 JSON。YAML、TOML 同 CSV 輸出可以透過選項使用。
- JSON 輸入接受 JSONC 註解（`//` 同 `/* */`）。相同格式嘅 JSONC/TOML/YAML 輸出會保留註解。`-i` 會就地編輯檔案。
- 過濾器語言係 jq。語言本身請睇 [jq 手冊](https://jqlang.org/manual/)。

## 快速例子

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

## 項目資料

| 項目 | 值 |
|------|--------|
| 語言 | Go 1.27+ with CGO |
| jq 引擎 | libjq 1.8.1 |
| 輸入格式 | JSON, TOML, YAML, CSV |
| 輸出格式 | JSON (預設), TOML, YAML, CSV |
| 授權 | MIT |
| 儲存庫 | https://github.com/raidkon-world/tq |

## 其他語言

所有譯本請睇[文件索引](../README.md)。
