# 命令列參考

`tq --help` 會印出完整選項清單。選項同 jq 1.8.1 一致，另外有格式選項。

## 同 jq 相容嘅選項

| 選項 | 說明 |
|--------|-------------|
| `-n`, `--null-input` | 將 `null` 作為唯一輸入值。 |
| `-R`, `--raw-input` | 將每一輸入列讀成字串。 |
| `-s`, `--slurp` | 將所有輸入讀入一個陣列。 |
| `-c`, `--compact-output` | 輸出緊湊 JSON，而唔係有縮排嘅 JSON。 |
| `-r`, `--raw-output` | 寫出字串時唔加引號。 |
| `--raw-output0` | 類似 `-r`，並喺每個值後面用 NUL 結束。 |
| `-j`, `--join-output` | 類似 `-r`，每個值後面唔加換行。 |
| `-a`, `--ascii-output` | 跳脫非 ASCII 字元。 |
| `-S`, `--sort-keys` | 輸出時將物件鍵排序。 |
| `-C`, `--color-output` | 就算唔係終端機都幫 JSON 上色。 |
| `-M`, `--monochrome-output` | 停用顏色。 |
| `--tab` | 用定位字元縮排。 |
| `--indent n` | 用 `n` 個空格縮排（`-1` 表示定位字元，最大 `7`）。 |
| `--unbuffered` | 每輸出一個值之後重新整理。 |
| `--stream` | 以串流方式解析輸入。 |
| `--stream-errors` | 類似 `--stream`，並將解析錯誤報告成陣列。 |
| `--seq` | 使用 `application/json-seq`（以 RS 分隔嘅 JSON）。 |
| `-f`, `--from-file` | 由檔案讀取過濾器。 |
| `-L`, `--library-path dir` | 喺目錄 `dir` 搜尋模組。 |
| `--arg name value` | 將 `$name` 綁定成字串。 |
| `--argjson name value` | 將 `$name` 綁定成 JSON 值。 |
| `--slurpfile name file` | 將 `$name` 綁定成來自 `file` 嘅 JSON 值陣列。 |
| `--rawfile name file` | 將 `$name` 綁定成 `file` 嘅原始內容。 |
| `--args` | 其餘參數會變成 `$ARGS.positional` 字串。 |
| `--jsonargs` | 其餘參數會變成 `$ARGS.positional` JSON 值。 |
| `-e`, `--exit-status` | 根據最後一個輸出值設定結束碼。 |
| `-b`, `--binary` | 為相容 jq 而接受。 |
| `-V`, `--version` | 印出版本。 |
| `--build-configuration` | 印出建置資訊。 |
| `-h`, `--help` | 印出說明。 |
| `--` | 停止解析選項。 |
| `--run-tests [file]` | 執行 jq 測試套件格式。 |

具名參數亦可以透過 `$ARGS.named` 使用。位置參數係 `$ARGS.positional`。

## tq 格式選項

| 選項 | 說明 |
|--------|-------------|
| `--input-format f` | `json`、`toml`、`yaml`、`csv` 或 `auto`（預設）。 |
| `--output-format f` | `json`（預設）、`toml`、`yaml` 或 `csv`。 |
| `--toml-input` | 等同於 `--input-format toml`. |
| `--yaml-input` | 等同於 `--input-format yaml`. |
| `--csv-input` | 等同於 `--input-format csv`. |
| `--toml-output` | 等同於 `--output-format toml`. |
| `--yaml-output` | 等同於 `--output-format yaml`. |
| `--csv-output` | 等同於 `--output-format csv`. |
| `--csv-no-header` | 將 CSV 當陣列而唔係物件。 |
| `-i`, `--in-place` | 重寫輸入檔案。相同格式嘅 JSONC/TOML/YAML 輸出會保留註解。 |

## 環境

| 變數 | 意思 |
|----------|---------|
| `JQ_COLORS` | libjq 用嘅配色，格式同 jq 一樣。 |
| `NO_COLOR` | 如果已設定而且唔係空，就停用顏色，除非畀咗 `-C`。 |

## 版本

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
