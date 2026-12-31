# การพัฒนา การทดสอบ และการออกรุ่น

## โครงสร้างคลัง

```text
cmd/tq/                 จุดเข้า CLI
internal/cli/           การแยกแฟล็กและขณะทำงาน
internal/format/        การแปลง JSON TOML YAML และ CSV
internal/libjq/         สะพาน CGO ไปยัง libjq
third_party/            ซอร์ส jq 1.8.1 ที่รวมมา
docs/<lang>/            เอกสารตามภาษา
install.sh              ตัวติดตั้ง Unix
install.bat             ตัวติดตั้ง Windows
```

## การสร้าง

```bash
make          # สร้าง libjq และ bin/tq
make test     # การทดสอบหน่วย
make cover    # การทดสอบ ล้มเหลวหากความครอบคลุมต่ำกว่า 100%
make clean
```

`internal/libjq` ห่อ `libjq` เพราะ `tq` รันตัวกรองด้วยเอนจิน jq จริง นั่นคือสิ่งที่ทำให้ภาษาเข้ากันได้กับ jq 1.8.1

## การทดสอบ

โครงการต้องการความครอบคลุมคำสั่ง **100%** ของแพ็กเกจ Go:

```bash
make cover
```

CI รันเป้าหมายเดียวกันทุกครั้งที่ push และ pull request ไปยัง `master`

## การออกรุ่น

เวิร์กโฟลว์ **Release** ทำงานทุกครั้งที่ push ไปยัง `master`:

1. อ่านรุ่นจาก `internal/cli/help.go`
2. ข้ามส่วนที่เหลือหากมี GitHub Release ของรุ่นนั้นอยู่แล้ว
3. รันการทดสอบ
4. สร้างไบนารีรุ่นสำหรับ Linux macOS และ Windows บน amd64 และ arm64 ไบนารี Linux สร้างในคอนเทนเนอร์ Alpine Docker และลิงก์แบบสแตติกกับ musl จึงไม่ต้องใช้ glibc
5. เผยแพร่ GitHub Release พร้อม:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## สัญญาอนุญาต

`tq` เผยแพร่ภายใต้ **สัญญาอนุญาต MIT** ดู [LICENSE](../../LICENSE).

`tq` ฝัง jq 1.8.1 ซึ่งใช้สัญญาอนุญาต MIT เช่นกัน ดู [NOTICE](../../NOTICE).
