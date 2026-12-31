# การติดตั้ง

## ข้อกำหนดสำหรับไบนารีที่สร้างไว้แล้ว

- Linux, macOS หรือ Windows
- amd64 หรือ arm64
- ไบนารีรุ่นเผยแพร่ไม่ต้องใช้ Go หรือคอมไพเลอร์ C
- ไบนารีรุ่น Linux ลิงก์แบบสแตติกและไม่ต้องใช้ glibc

## ติดตั้งจาก GitHub Releases

Linux และ macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

พร้อมท์คำสั่ง Windows:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

ตัวติดตั้ง Unix เขียน `tq` ไปที่ `/usr/local/bin` เมื่อไดเรกทอรีนั้นเขียนได้ ไม่เช่นนั้นไปที่ `$HOME/.local/bin` ตัวติดตั้ง Windows เขียน `%LOCALAPPDATA%\tq\tq.exe` และเพิ่มไดเรกทอรีนั้นใน `PATH` ของผู้ใช้

### ตัวแปรสภาพแวดล้อมของตัวติดตั้ง

| ตัวแปร | ความหมาย |
|----------|---------|
| `TQ_VERSION` | แท็กรุ่น เช่น `v0.0.1` ค่าเริ่มต้น: `latest` |
| `TQ_INSTALL_DIR` | ไดเรกทอรีปลายทางของไบนารี |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## ดาวน์โหลดด้วยตนเอง

ดาวน์โหลดไฟล์ที่ตรงกับระบบปฏิบัติการและซีพียูจาก [รุ่นล่าสุด](https://github.com/raidkon-world/tq/releases/latest):

| ไฟล์ | แพลตฟอร์ม |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | คลังซอร์ส |
| `SHA256SUMS` | ค่าตรวจสอบ |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

ตรวจสอบค่าตรวจสอบ:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## สร้างจากซอร์ส

ข้อกำหนด:

- Go 1.27 หรือใหม่กว่า
- `gcc` และ `make`
- ซอร์ส jq ที่รวมมาใน `third_party/jq-1.8.1.tar.gz`

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` สร้าง `libjq` ไปที่ `.deps/install` แล้วสร้าง `tq` ด้วย CGO

## ถอนการติดตั้ง

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
