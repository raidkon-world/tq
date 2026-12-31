# Cách dùng

## Cú pháp

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Nếu không có bộ lọc và đầu vào chuẩn không phải thiết bị đầu cuối, `tq` dùng `.`.

## JSON, định dạng mặc định

`tq` đọc một luồng giá trị JSON, giống `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

Phân tích JSON dùng bộ phân tích jq, gồm các mở rộng jq như `NaN` và `Infinity` (cả hai thành `null` sau khi chuyển sang số IEEE, khớp jq).

Đầu vào JSON cũng có thể chứa chú thích JSONC (`//` và `/* */`). Chuỗi như `"http://example.com"` không bị đổi. Khi đầu ra JSON giữ tài liệu gốc, các chú thích đó được bảo toàn:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML và CSV

Khi tên tệp kết thúc bằng `.toml`, `.yaml`, `.yml` hoặc `.csv`, `tq` chọn định dạng đó tự động:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Với đầu vào chuẩn, hãy đặt định dạng tường minh:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Hoặc dùng `--input-format json|toml|yaml|csv|auto`.

### Quy tắc CSV

- Mặc định hàng đầu được coi là tiêu đề. Mỗi hàng tiếp theo thành một đối tượng.
- `--csv-no-header` đọc CSV như mảng các mảng.
- Trường CSV là chuỗi. Hãy chuyển chúng trong bộ lọc, ví dụ `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Giá trị YAML và TOML

- Tài liệu YAML được chuyển sang mô hình dữ liệu jq. Nhiều tài liệu YAML thành nhiều đầu vào jq.
- Bảng TOML thành đối tượng. Ngày giờ TOML thành chuỗi RFC 3339.
- Khi đầu ra vẫn ở cùng định dạng TOML hoặc YAML, `tq` viết lại tài liệu gốc và giữ chú thích.

## Định dạng đầu ra

Đầu ra mặc định là JSON đẹp, trừ khi đặt `-c`.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- Đầu ra TOML yêu cầu mỗi kết quả là một đối tượng.
- Đầu ra CSV yêu cầu mỗi kết quả là một mảng. Mảng đối tượng ghi hàng tiêu đề trừ khi đặt `--csv-no-header`.
- Đầu ra TOML và YAML cùng định dạng giữ chú thích từ tài liệu đầu vào.
- Chú thích JSONC được giữ khi JSON được viết lại thành JSON. `-c` vẫn ghi JSON gọn không chú thích.

## Sửa tại chỗ

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` ghi mỗi tệp qua tệp tạm rồi thay thế bản gốc. Nếu bộ lọc thất bại, tệp gốc không đổi. Với `-i`, định dạng đầu ra mặc định theo định dạng tệp, nên tệp `.json` vẫn là JSON và tệp `.toml` vẫn là TOML.

## Bộ lọc

Bộ lọc là một chương trình jq. Mẫu thường dùng:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Đặt bộ lọc trong dấu ngoặc kép để shell không khai triển `|`, `*` hoặc khoảng trắng.

## Tệp và đầu vào chuẩn

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Nếu không có tệp, `tq` đọc đầu vào chuẩn.

## Văn bản thô

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Trạng thái thoát

| Mã | Ý nghĩa |
|------|---------|
| 0 | Thành công |
| 1 | `-e` và đầu ra cuối là `false` hoặc `null` |
| 2 | Lỗi cách dùng hoặc hệ thống |
| 3 | Lỗi biên dịch bộ lọc |
| 4 | `-e` và không có đầu ra nào được tạo |
| 5 | Lỗi phân tích hoặc lúc chạy |

`halt` và `halt_error` dùng cùng mã như jq.
