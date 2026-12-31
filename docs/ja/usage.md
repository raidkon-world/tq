# 使い方

## 書式

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

フィルタが指定されず、標準入力が端末でない場合、`tq` は `.` を使います。

## 既定形式の JSON

`tq` は `jq` と同じように JSON 値のストリームを読みます:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON の解析は jq パーサを使い、`NaN` や `Infinity` などの jq 拡張も含みます（IEEE 数値へ変換した後、どちらも `null` になり、jq と同じです）。

JSON 入力には JSONC コメント（`//` と `/* */`）も含められます。`"http://example.com"` のような文字列はそのままです。JSON 出力が元の文書を保つ場合、それらのコメントは保持されます:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML および CSV

ファイル名が `.toml`、`.yaml`、`.yml`、`.csv` で終わるとき、`tq` はその形式を自動選択します:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

標準入力では形式を明示してください:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

または `--input-format json|toml|yaml|csv|auto` を使います。

### CSV の規則

- 既定では先頭行をヘッダとして扱います。続く各行はオブジェクトになります。
- `--csv-no-header` は CSV を配列の配列として読みます。
- CSV のフィールドは文字列です。フィルタ内で `tonumber` などにより変換してください。

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML と TOML の値

- YAML 文書は jq のデータモデルへ変換されます。複数の YAML 文書は複数の jq 入力になります。
- TOML のテーブルはオブジェクトになります。TOML の日時は RFC 3339 文字列になります。
- 出力が同じ TOML または YAML 形式のままなら、`tq` は元の文書を書き換え、コメントを保持します。

## 出力形式

既定の出力は、`-c` が無い限り整形された JSON です。

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML 出力では各結果がオブジェクトである必要があります。
- CSV 出力では各結果が配列である必要があります。オブジェクトの配列は `--csv-no-header` が無い限りヘッダ行を書き出します。
- 同じ形式の TOML および YAML 出力は入力文書のコメントを保持します。
- JSON を JSON として書き換えるとき JSONC コメントは保持されます。`-c` は引き続きコメントなしのコンパクト JSON を書き出します。

## その場での編集

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` は各ファイルを一時ファイル経由で書き、その後元のファイルを置き換えます。フィルタが失敗した場合、元のファイルは変わりません。`-i` では既定の出力形式がファイル形式に従うため、`.json` ファイルは JSON のまま、`.toml` ファイルは TOML のままです。

## フィルタ

フィルタは jq プログラムです。よく使う形:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

シェルが `|`、`*`、空白を展開しないよう、フィルタは引用符で囲んでください。

## ファイルと標準入力

```bash
tq -c . a.json b.json
tq -c . *.toml
```

ファイルが無い場合、`tq` は標準入力を読みます。

## 生テキスト

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## 終了ステータス

| コード | 意味 |
|------|---------|
| 0 | 成功 |
| 1 | `-e` かつ最後の出力が `false` または `null` |
| 2 | 使い方またはシステムエラー |
| 3 | フィルタのコンパイルエラー |
| 4 | `-e` かつ出力が生成されなかった |
| 5 | 解析または実行時エラー |

`halt` と `halt_error` は jq と同じコードを使います。
