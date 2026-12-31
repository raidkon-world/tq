# การใช้งาน

## รูปแบบคำสั่ง

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

หากไม่ระบุตัวกรองและข้อมูลเข้ามาตรฐานไม่ใช่เทอร์มินัล `tq` ใช้ `.`

## JSON รูปแบบเริ่มต้น

`tq` อ่านสตรีมของค่า JSON เช่นเดียวกับ `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

การแยกวิเคราะห์ JSON ใช้ตัวแยกของ jq รวมส่วนขยาย jq เช่น `NaN` และ `Infinity` (ทั้งคู่กลายเป็น `null` หลังแปลงเป็นตัวเลข IEEE ตรงกับ jq)

อินพุต JSON อาจมีความคิดเห็น JSONC (`//` และ `/* */`) ได้ด้วย สตริงเช่น `"http://example.com"` ไม่ถูกเปลี่ยน เมื่อเอาต์พุต JSON คงเอกสารต้นฉบับ ความคิดเห็นเหล่านั้นจะถูกเก็บไว้:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML และ CSV

เมื่อชื่อไฟล์ลงท้ายด้วย `.toml` `.yaml` `.yml` หรือ `.csv` `tq` จะเลือกรูปแบบนั้นอัตโนมัติ:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

สำหรับข้อมูลเข้ามาตรฐาน ให้ตั้งรูปแบบอย่างชัดเจน:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

หรือใช้ `--input-format json|toml|yaml|csv|auto`

### กฎ CSV

- โดยค่าเริ่มต้นแถวแรกถือเป็นส่วนหัว แต่ละแถวถัดไปกลายเป็นออบเจ็กต์
- `--csv-no-header` อ่าน CSV เป็นอาร์เรย์ของอาร์เรย์
- ฟิลด์ CSV เป็นสตริง แปลงในตัวกรอง เช่น `tonumber`

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### ค่า YAML และ TOML

- เอกสาร YAML ถูกแปลงเป็นโมเดลข้อมูล jq เอกสาร YAML หลายฉบับกลายเป็นข้อมูลเข้า jq หลายรายการ
- ตาราง TOML กลายเป็นออบเจ็กต์ วันที่เวลา TOML กลายเป็นสตริง RFC 3339
- เมื่อเอาต์พุตยังเป็นรูปแบบ TOML หรือ YAML เดิม `tq` จะเขียนเอกสารต้นฉบับใหม่และคงความคิดเห็นไว้

## รูปแบบเอาต์พุต

เอาต์พุตเริ่มต้นคือ JSON ที่จัดรูป เว้นแต่ตั้ง `-c`

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- เอาต์พุต TOML กำหนดให้แต่ละผลลัพธ์เป็นออบเจ็กต์
- เอาต์พุต CSV กำหนดให้แต่ละผลลัพธ์เป็นอาร์เรย์ อาร์เรย์ของออบเจ็กต์เขียนแถวส่วนหัว เว้นแต่ตั้ง `--csv-no-header`
- เอาต์พุต TOML และ YAML รูปแบบเดียวกันคงความคิดเห็นจากเอกสารอินพุต
- ความคิดเห็น JSONC จะถูกเก็บเมื่อเขียน JSON ใหม่เป็น JSON `-c` ยังเขียน JSON แบบกระชับโดยไม่มีความคิดเห็น

## การแก้ไขในที่เดิม

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` เขียนแต่ละไฟล์ผ่านไฟล์ชั่วคราวแล้วแทนที่ต้นฉบับ หากตัวกรองล้มเหลว ไฟล์ต้นฉบับจะไม่เปลี่ยน เมื่อใช้ `-i` รูปแบบเอาต์พุตเริ่มต้นจะตามรูปแบบไฟล์ ดังนั้นไฟล์ `.json` จะยังเป็น JSON และไฟล์ `.toml` จะยังเป็น TOML

## ตัวกรอง

ตัวกรองคือโปรแกรม jq รูปแบบที่ใช้บ่อย:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

ใส่ตัวกรองในเครื่องหมายคำพูดเพื่อไม่ให้เชลล์ขยาย `|` `*` หรือช่องว่าง

## ไฟล์และข้อมูลเข้ามาตรฐาน

```bash
tq -c . a.json b.json
tq -c . *.toml
```

หากไม่ระบุไฟล์ `tq` อ่านข้อมูลเข้ามาตรฐาน

## ข้อความดิบ

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## สถานะออก

| รหัส | ความหมาย |
|------|---------|
| 0 | สำเร็จ |
| 1 | `-e` และเอาต์พุตสุดท้ายเป็น `false` หรือ `null` |
| 2 | ข้อผิดพลาดการใช้งานหรือระบบ |
| 3 | ข้อผิดพลาดการคอมไพล์ตัวกรอง |
| 4 | `-e` และไม่มีเอาต์พุต |
| 5 | ข้อผิดพลาดการแยกวิเคราะห์หรือขณะทำงาน |

`halt` และ `halt_error` ใช้รหัสเดียวกับ jq
