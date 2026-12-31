# 開発、テスト、リリース

## リポジトリ構成

```text
cmd/tq/                 CLI の入口
internal/cli/           フラグ解析と実行
internal/format/        JSON、TOML、YAML、CSV の変換
internal/libjq/         libjq への CGO ブリッジ
third_party/            同梱の jq 1.8.1 ソース
docs/<lang>/            言語別ドキュメント
install.sh              Unix インストーラ
install.bat             Windows インストーラ
```

## ビルド

```bash
make          # libjq と bin/tq をビルド
make test     # 単体テスト
make cover    # テスト。カバレッジが 100% 未満なら失敗
make clean
```

`internal/libjq` は `libjq` を包みます。`tq` が本物の jq エンジンでフィルタを実行するためです。これにより言語が jq 1.8.1 と互換になります。

## テスト

プロジェクトは Go パッケージの文カバレッジ **100%** を要求します:

```bash
make cover
```

CI は `master` への各 push と pull request で同じターゲットを実行します。

## リリース

**Release** ワークフローは `master` への各 push で実行されます:

1. `internal/cli/help.go` からバージョンを読み取ります。
2. そのバージョンの GitHub Release が既にある場合は残りをスキップします。
3. テストを実行します。
4. Linux、macOS、Windows の amd64 と arm64 向けリリースバイナリをビルドします。 Linux バイナリは Alpine の Docker コンテナでビルドし、musl に静的リンクするため glibc は不要です。
5. 次を含む GitHub Release を公開します:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## ライセンス

`tq` は **MIT ライセンス** で公開されています。参照: [LICENSE](../../LICENSE).

`tq` は jq 1.8.1 を組み込んでおり、これも MIT ライセンスです。参照: [NOTICE](../../NOTICE).
