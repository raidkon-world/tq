# tq ドキュメント

`tq` は [`jq`](https://jqlang.org/) と同様のコマンドラインプロセッサです。構造化入力に **jq 1.8.1** のフィルタを適用し、結果を標準出力へ書き出します。

`jq` と異なり、`tq` は **JSON、TOML、YAML、CSV** を読めます。フィルタ言語、フラグ、終了コードは jq 1.8.1 に従います。エンジンは本物の `libjq` ライブラリなので、モジュール、`inputs`、`halt_error`、`--stream` などの jq 機能は `jq` と同じように動作します。

## 目次

1. [インストール](installation.md)
2. [使い方](usage.md)
3. [コマンドラインリファレンス](cli.md)
4. [開発、テスト、リリース](development.md)

## tq の役割

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- 既定の入力は `jq` と同じく JSON です。
- `.toml`、`.yaml`、`.yml`、`.csv` で終わるファイルは自動検出されます。
- 既定の出力は JSON です。YAML、TOML、CSV 出力はフラグで利用できます。
- JSON 入力は JSONC コメント（`//` と `/* */`）を受け付けます。同じ形式の JSONC/TOML/YAML 出力はコメントを保持します。`-i` はファイルをその場で編集します。
- フィルタ言語は jq です。言語自体は [jq マニュアル](https://jqlang.org/manual/) を参照してください。

## 簡単な例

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

## プロジェクト情報

| 項目 | 値 |
|------|--------|
| 言語 | Go 1.27+ with CGO |
| jq エンジン | libjq 1.8.1 |
| 入力形式 | JSON, TOML, YAML, CSV |
| 出力形式 | JSON (既定), TOML, YAML, CSV |
| ライセンス | MIT |
| リポジトリ | https://github.com/raidkon-world/tq |

## 他の言語

すべての翻訳は[ドキュメント索引](../README.md)を参照してください。
