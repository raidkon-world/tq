# Phát triển, kiểm thử và phát hành

## Bố cục kho mã

```text
cmd/tq/                 Điểm vào CLI
internal/cli/           Phân tích cờ và lúc chạy
internal/format/        Chuyển đổi JSON, TOML, YAML và CSV
internal/libjq/         Cầu CGO tới libjq
third_party/            Mã nguồn jq 1.8.1 đi kèm
docs/<lang>/            Tài liệu theo ngôn ngữ
install.sh              Trình cài Unix
install.bat             Trình cài Windows
```

## Dựng

```bash
make          # dựng libjq và bin/tq
make test     # kiểm thử đơn vị
make cover    # kiểm thử; thất bại nếu độ phủ dưới 100%
make clean
```

`internal/libjq` bọc `libjq` vì `tq` chạy bộ lọc bằng động cơ jq thật. Đó là điều giữ ngôn ngữ tương thích với jq 1.8.1.

## Kiểm thử

Dự án yêu cầu độ phủ câu lệnh **100%** của các gói Go:

```bash
make cover
```

CI chạy cùng mục tiêu trên mỗi lần đẩy và yêu cầu kéo tới `master`.

## Phát hành

Quy trình **Release** chạy trên mỗi lần push lên `master`:

1. Đọc phiên bản từ `internal/cli/help.go`.
2. Bỏ qua phần còn lại nếu GitHub Release cho phiên bản đó đã tồn tại.
3. Chạy kiểm thử.
4. Dựng tệp nhị phân phát hành cho Linux, macOS và Windows trên amd64 và arm64. Tệp nhị phân Linux được dựng trong container Docker Alpine và liên kết tĩnh với musl, nên không cần glibc.
5. Xuất bản GitHub Release với:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Giấy phép

`tq` được phát hành theo **Giấy phép MIT**. Xem [LICENSE](../../LICENSE).

`tq` nhúng jq 1.8.1, cũng theo giấy phép MIT. Xem [NOTICE](../../NOTICE).
