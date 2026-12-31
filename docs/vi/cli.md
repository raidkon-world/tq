# Tham chiếu dòng lệnh

`tq --help` in danh sách tùy chọn đầy đủ. Tùy chọn khớp jq 1.8.1, cộng thêm cờ định dạng.

## Tùy chọn tương thích jq

| Tùy chọn | Mô tả |
|--------|-------------|
| `-n`, `--null-input` | Dùng `null` làm giá trị đầu vào duy nhất. |
| `-R`, `--raw-input` | Đọc mỗi dòng đầu vào như một chuỗi. |
| `-s`, `--slurp` | Đọc mọi đầu vào vào một mảng. |
| `-c`, `--compact-output` | JSON gọn thay vì JSON đẹp. |
| `-r`, `--raw-output` | Ghi chuỗi không có dấu ngoặc kép. |
| `--raw-output0` | Như `-r`, và kết thúc mỗi giá trị bằng NUL. |
| `-j`, `--join-output` | Như `-r`, không xuống dòng sau mỗi giá trị. |
| `-a`, `--ascii-output` | Thoát ký tự không phải ASCII. |
| `-S`, `--sort-keys` | Sắp xếp khóa đối tượng khi xuất. |
| `-C`, `--color-output` | Tô màu JSON dù không phải thiết bị đầu cuối. |
| `-M`, `--monochrome-output` | Tắt màu. |
| `--tab` | Thụt lề bằng tab. |
| `--indent n` | Thụt lề bằng `n` khoảng trắng (`-1` nghĩa là tab, tối đa `7`). |
| `--unbuffered` | Xả bộ đệm sau mỗi giá trị đầu ra. |
| `--stream` | Phân tích đầu vào theo kiểu luồng. |
| `--stream-errors` | Như `--stream`, và báo lỗi phân tích dưới dạng mảng. |
| `--seq` | Dùng `application/json-seq` (JSON tách bằng RS). |
| `-f`, `--from-file` | Đọc bộ lọc từ tệp. |
| `-L`, `--library-path dir` | Tìm mô-đun trong thư mục `dir`. |
| `--arg name value` | Gắn `$name` với một chuỗi. |
| `--argjson name value` | Gắn `$name` với một giá trị JSON. |
| `--slurpfile name file` | Gắn `$name` với mảng giá trị JSON từ `file`. |
| `--rawfile name file` | Gắn `$name` với nội dung thô của `file`. |
| `--args` | Các đối số còn lại thành chuỗi `$ARGS.positional`. |
| `--jsonargs` | Các đối số còn lại thành giá trị JSON `$ARGS.positional`. |
| `-e`, `--exit-status` | Đặt mã thoát từ giá trị đầu ra cuối. |
| `-b`, `--binary` | Được chấp nhận để tương thích jq. |
| `-V`, `--version` | In phiên bản. |
| `--build-configuration` | In thông tin dựng. |
| `-h`, `--help` | In trợ giúp. |
| `--` | Dừng phân tích tùy chọn. |
| `--run-tests [file]` | Chạy định dạng bộ kiểm thử jq. |

Đối số có tên cũng có sẵn dưới dạng `$ARGS.named`. Đối số vị trí là `$ARGS.positional`.

## Tùy chọn định dạng của tq

| Tùy chọn | Mô tả |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv`, hoặc `auto` (mặc định). |
| `--output-format f` | `json` (mặc định), `toml`, `yaml`, hoặc `csv`. |
| `--toml-input` | Giống `--input-format toml`. |
| `--yaml-input` | Giống `--input-format yaml`. |
| `--csv-input` | Giống `--input-format csv`. |
| `--toml-output` | Giống `--output-format toml`. |
| `--yaml-output` | Giống `--output-format yaml`. |
| `--csv-output` | Giống `--output-format csv`. |
| `--csv-no-header` | Coi CSV là mảng thay vì đối tượng. |
| `-i`, `--in-place` | Viết lại các tệp đầu vào. Đầu ra JSONC/TOML/YAML cùng định dạng giữ chú thích. |

## Môi trường

| Biến | Ý nghĩa |
|----------|---------|
| `JQ_COLORS` | Bảng màu libjq dùng, cùng định dạng với jq. |
| `NO_COLOR` | Nếu được đặt và không rỗng, tắt màu trừ khi có `-C`. |

## Phiên bản

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
