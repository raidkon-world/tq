# เอกสาร tq

`tq` เป็นตัวประมวลผลบรรทัดคำสั่งในแบบ [`jq`](https://jqlang.org/) ใช้ตัวกรอง **jq 1.8.1** กับข้อมูลเข้าที่มีโครงสร้าง และเขียนผลลัพธ์ไปยังเอาต์พุตมาตรฐาน

ต่างจาก `jq` โปรแกรม `tq` อ่าน **JSON, TOML, YAML และ CSV** ได้ ภาษาตัวกรอง แฟล็ก และรหัสออกตาม jq 1.8.1 เอนจินคือไลบรารี `libjq` จริง ดังนั้นโมดูล `inputs` `halt_error` `--stream` และคุณลักษณะ jq อื่นทำงานเหมือนใน `jq`

## สารบัญ

1. [การติดตั้ง](installation.md)
2. [การใช้งาน](usage.md)
3. [เอกสารอ้างอิงบรรทัดคำสั่ง](cli.md)
4. [การพัฒนา การทดสอบ และการออกรุ่น](development.md)

## tq ทำอะไร

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- ข้อมูลเข้าเริ่มต้นคือ JSON เช่นเดียวกับ `jq`
- ไฟล์ที่ลงท้ายด้วย `.toml` `.yaml` `.yml` หรือ `.csv` จะถูกตรวจจับอัตโนมัติ
- เอาต์พุตเริ่มต้นคือ JSON เอาต์พุต YAML TOML และ CSV ใช้ได้ผ่านแฟล็ก
- อินพุต JSON รับความคิดเห็น JSONC (`//` และ `/* */`) เอาต์พุต JSONC/TOML/YAML รูปแบบเดียวกันคงความคิดเห็นไว้ `-i` แก้ไขไฟล์ในที่เดิม
- ภาษาตัวกรองคือ jq ดูภาษาเองที่ [คู่มือ jq](https://jqlang.org/manual/)

## ตัวอย่างสั้น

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

## ข้อมูลโครงการ

| รายการ | ค่า |
|------|--------|
| ภาษา | Go 1.27+ with CGO |
| เอนจิน jq | libjq 1.8.1 |
| รูปแบบข้อมูลเข้า | JSON, TOML, YAML, CSV |
| รูปแบบเอาต์พุต | JSON (ค่าเริ่มต้น), TOML, YAML, CSV |
| สัญญาอนุญาต | MIT |
| คลัง | https://github.com/raidkon-world/tq |

## ภาษาอื่น

ดูคำแปลทั้งหมดที่ [ดัชนีเอกสาร](../README.md)
