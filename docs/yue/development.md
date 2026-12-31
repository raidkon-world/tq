# 開發、測試同發佈

## 儲存庫結構

```text
cmd/tq/                 CLI 入口
internal/cli/           選項解析同執行
internal/format/        JSON、TOML、YAML 同 CSV 轉換
internal/libjq/         去 libjq 嘅 CGO 橋接
third_party/            內建嘅 jq 1.8.1 原始碼
docs/<lang>/            按語言劃分嘅文件
install.sh              Unix 安裝程式
install.bat             Windows 安裝程式
```

## 建置

```bash
make          # 建置 libjq 同 bin/tq
make test     # 單元測試
make cover    # 測試；覆蓋率低過 100% 就失敗
make clean
```

`internal/libjq` 包住 `libjq`，因為 `tq` 用真正嘅 jq 引擎執行過濾器。呢個就係語言同 jq 1.8.1 保持相容嘅原因。

## 測試

項目要求 Go 套件達到 **100%** 陳述式覆蓋率：

```bash
make cover
```

CI 喺每次向 `master` 推送同發出拉取請求時執行同一個目標。

## 發佈

**Release** 工作流程會喺每次 push 去 `master` 時執行：

1. 由 `internal/cli/help.go` 讀取版本。
2. 如果該版本嘅 GitHub Release 已經存在，就跳過其餘步驟。
3. 執行測試。
4. 為 Linux、macOS 同 Windows 嘅 amd64 同 arm64 建置發佈二進位檔。 Linux 二進位檔會喺 Alpine Docker 容器入面建置，並且同 musl 靜態連結，所以唔使 glibc。
5. 發佈包含以下檔案嘅 GitHub Release：
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## 授權

`tq` 以 **MIT 授權** 發佈。請睇 [LICENSE](../../LICENSE).

`tq` 內嵌 jq 1.8.1，後者同樣用 MIT 授權。請睇 [NOTICE](../../NOTICE).
