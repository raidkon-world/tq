# コマンドラインリファレンス

`tq --help` はオプションの全一覧を表示します。オプションは jq 1.8.1 に加え、形式フラグがあります。

## jq 互換オプション

| オプション | 説明 |
|--------|-------------|
| `-n`, `--null-input` | 単一の入力値として `null` を使う。 |
| `-R`, `--raw-input` | 各入力行を文字列として読む。 |
| `-s`, `--slurp` | すべての入力を 1 つの配列に読む。 |
| `-c`, `--compact-output` | 整形 JSON ではなくコンパクト JSON。 |
| `-r`, `--raw-output` | 文字列を引用符なしで書く。 |
| `--raw-output0` | `-r` と同様で、各値を NUL で終える。 |
| `-j`, `--join-output` | `-r` と同様で、各値の後に改行を付けない。 |
| `-a`, `--ascii-output` | 非 ASCII 文字をエスケープする。 |
| `-S`, `--sort-keys` | 出力時にオブジェクトのキーを並べ替える。 |
| `-C`, `--color-output` | 端末でなくても JSON に色を付ける。 |
| `-M`, `--monochrome-output` | 色を無効にする。 |
| `--tab` | タブでインデントする。 |
| `--indent n` | `n` 個の空白でインデントする（`-1` はタブ、最大 `7`）。 |
| `--unbuffered` | 各出力値の後にフラッシュする。 |
| `--stream` | 入力をストリーミング方式で解析する。 |
| `--stream-errors` | `--stream` と同様で、解析エラーを配列として報告する。 |
| `--seq` | `application/json-seq`（RS 区切り JSON）を使う。 |
| `-f`, `--from-file` | フィルタをファイルから読む。 |
| `-L`, `--library-path dir` | ディレクトリ `dir` でモジュールを探す。 |
| `--arg name value` | `$name` を文字列に束縛する。 |
| `--argjson name value` | `$name` を JSON 値に束縛する。 |
| `--slurpfile name file` | `$name` を `file` からの JSON 値の配列に束縛する。 |
| `--rawfile name file` | `$name` を `file` の生内容に束縛する。 |
| `--args` | 残りの引数が `$ARGS.positional` の文字列になる。 |
| `--jsonargs` | 残りの引数が `$ARGS.positional` の JSON 値になる。 |
| `-e`, `--exit-status` | 最後の出力値から終了コードを設定する。 |
| `-b`, `--binary` | jq 互換のため受け付ける。 |
| `-V`, `--version` | バージョンを表示する。 |
| `--build-configuration` | ビルド情報を表示する。 |
| `-h`, `--help` | ヘルプを表示する。 |
| `--` | オプション解析を止める。 |
| `--run-tests [file]` | jq テストスイート形式を実行する。 |

名前付き引数は `$ARGS.named` としても利用できます。位置引数は `$ARGS.positional` です。

## tq の形式オプション

| オプション | 説明 |
|--------|-------------|
| `--input-format f` | `json`、`toml`、`yaml`、`csv`、または `auto`（既定）。 |
| `--output-format f` | `json`（既定）、`toml`、`yaml`、または `csv`。 |
| `--toml-input` | 次と同じ `--input-format toml`. |
| `--yaml-input` | 次と同じ `--input-format yaml`. |
| `--csv-input` | 次と同じ `--input-format csv`. |
| `--toml-output` | 次と同じ `--output-format toml`. |
| `--yaml-output` | 次と同じ `--output-format yaml`. |
| `--csv-output` | 次と同じ `--output-format csv`. |
| `--csv-no-header` | CSV をオブジェクトではなく配列として扱う。 |
| `-i`, `--in-place` | 入力ファイルを書き換えます。同じ形式の JSONC/TOML/YAML 出力はコメントを保持します。 |

## 環境

| 変数 | 意味 |
|----------|---------|
| `JQ_COLORS` | libjq が使う配色。形式は jq と同じ。 |
| `NO_COLOR` | 設定されていて空でなければ、`-C` が無い限り色を無効にする。 |

## バージョン

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
