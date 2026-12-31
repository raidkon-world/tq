# Tài liệu tq

`tq` là bộ xử lý dòng lệnh theo phong cách [`jq`](https://jqlang.org/). Nó áp dụng bộ lọc **jq 1.8.1** lên đầu vào có cấu trúc và ghi kết quả ra đầu ra chuẩn.

Khác với `jq`, `tq` có thể đọc **JSON, TOML, YAML và CSV**. Ngôn ngữ bộ lọc, cờ và mã thoát tuân theo jq 1.8.1. Động cơ là thư viện `libjq` thật, nên mô-đun, `inputs`, `halt_error`, `--stream` và các tính năng jq khác hoạt động như trong `jq`.

## Mục lục

1. [Cài đặt](installation.md)
2. [Cách dùng](usage.md)
3. [Tham chiếu dòng lệnh](cli.md)
4. [Phát triển, kiểm thử và phát hành](development.md)

## tq làm gì

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- Đầu vào mặc định là JSON, giống `jq`.
- Tệp kết thúc bằng `.toml`, `.yaml`, `.yml` hoặc `.csv` được nhận diện tự động.
- Đầu ra mặc định là JSON. Đầu ra YAML, TOML và CSV có sẵn qua cờ.
- Đầu vào JSON chấp nhận chú thích JSONC (`//` và `/* */`). Đầu ra JSONC/TOML/YAML cùng định dạng giữ chú thích. `-i` sửa tệp tại chỗ.
- Ngôn ngữ bộ lọc là jq. Xem [sổ tay jq](https://jqlang.org/manual/) cho chính ngôn ngữ đó.

## Ví dụ nhanh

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

## Thông tin dự án

| Mục | Giá trị |
|------|--------|
| Ngôn ngữ | Go 1.27+ with CGO |
| Động cơ jq | libjq 1.8.1 |
| Định dạng đầu vào | JSON, TOML, YAML, CSV |
| Định dạng đầu ra | JSON (mặc định), TOML, YAML, CSV |
| Giấy phép | MIT |
| Kho mã | https://github.com/raidkon-world/tq |

## Ngôn ngữ khác

Xem [mục lục tài liệu](../README.md) cho mọi bản dịch.
