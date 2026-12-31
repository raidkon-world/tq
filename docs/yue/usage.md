# 用法

## 概要

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

如果冇畀過濾器，而且標準輸入唔係終端機，`tq` 會用 `.`。

## JSON 係預設格式

`tq` 會好似 `jq` 咁讀 JSON 值串流：

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON 解析用 jq 解析器，包括 `NaN` 同 `Infinity` 等 jq 擴充（轉成 IEEE 數字之後兩者都會變成 `null`，同 jq 一致）。

## TOML, YAML 同 CSV

當檔名以 `.toml`、`.yaml`、`.yml` 或 `.csv` 結尾時，`tq` 會自動揀呢個格式：

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

標準輸入請明確指定格式：

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

或者用 `--input-format json|toml|yaml|csv|auto`。

### CSV 規則

- 預設將第一列當表頭。之後每一列會變成一個物件。
- `--csv-no-header` 會將 CSV 讀成陣列嘅陣列。
- CSV 欄位係字串。請喺過濾器入面轉換，例如用 `tonumber`。

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML 同 TOML 值

- YAML 文件會轉成 jq 資料模型。多份 YAML 文件會變成多個 jq 輸入。
- TOML 表會變成物件。TOML 日期時間會變成 RFC 3339 字串。
- 轉換之後唔保證 TOML/YAML 物件鍵嘅次序。

## 輸出格式

預設輸出係有縮排嘅 JSON，除非設定咗 `-c`。

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML 輸出要求每個結果都係物件。
- CSV 輸出要求每個結果都係陣列。物件陣列會寫入表頭列，除非設定咗 `--csv-no-header`。

## 過濾器

過濾器係一段 jq 程式。常見寫法：

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

請將過濾器加引號，以免 shell 展開 `|`、`*` 或者空白。

## 檔案同標準輸入

```bash
tq -c . a.json b.json
tq -c . *.toml
```

如果冇畀檔案，`tq` 會讀標準輸入。

## 原始文字

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## 結束狀態

| 代碼 | 意思 |
|------|---------|
| 0 | 成功 |
| 1 | 用咗 `-e`，而且最後一次輸出係 `false` 或 `null` |
| 2 | 用法或系統錯誤 |
| 3 | 過濾器編譯錯誤 |
| 4 | 用咗 `-e`，而且冇產生輸出 |
| 5 | 解析或執行期錯誤 |

`halt` 同 `halt_error` 用同 jq 一樣嘅代碼。
