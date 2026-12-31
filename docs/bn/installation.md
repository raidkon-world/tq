# ইনস্টলেশন

## প্রস্তুত বাইনারির প্রয়োজনীয়তা

- Linux, macOS বা Windows
- amd64 বা arm64
- রিলিজ বাইনারির জন্য Go বা C কম্পাইলার লাগে না
- Linux রিলিজ বাইনারি স্ট্যাটিকভাবে লিঙ্ক করা এবং glibc লাগে না

## GitHub Releases থেকে ইনস্টল

Linux ও macOS:

```bash
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh | sh
```

Windows কমান্ড প্রম্পট:

```bat
curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.bat -o install.bat && install.bat
```

Unix ইনস্টলার `/usr/local/bin` লেখার যোগ্য হলে সেখানে `tq` লেখে, না হলে `$HOME/.local/bin`-এ। Windows ইনস্টলার `%LOCALAPPDATA%\tq\tq.exe` লেখে এবং সেই ডিরেক্টরি ব্যবহারকারীর `PATH`-এ যোগ করে।

### ইনস্টলার পরিবেশ চলক

| চলক | অর্থ |
|----------|---------|
| `TQ_VERSION` | রিলিজ ট্যাগ যেমন `v0.0.1`। ডিফল্ট: `latest`। |
| `TQ_INSTALL_DIR` | বাইনারির গন্তব্য ডিরেক্টরি। |

```bash
TQ_VERSION=v0.0.1 TQ_INSTALL_DIR="$HOME/bin" sh -c "$(curl -fsSL https://github.com/raidkon-world/tq/releases/latest/download/install.sh)"
```

## ম্যানুয়াল ডাউনলোড

[সর্বশেষ রিলিজ](https://github.com/raidkon-world/tq/releases/latest) থেকে আপনার OS ও CPU-র সাথে মিল থাকা ফাইল নামান:

| ফাইল | প্ল্যাটফর্ম |
|------|----------|
| `tq.linux.amd64` | Linux x86-64 |
| `tq.linux.arm64` | Linux ARM64 |
| `tq.darwin.amd64` | macOS Intel |
| `tq.darwin.arm64` | macOS Apple Silicon |
| `tq.windows.amd64.exe` | Windows x86-64 |
| `tq.windows.arm64.exe` | Windows ARM64 |
| `tq-src.tar.gz` | সোর্স আর্কাইভ |
| `SHA256SUMS` | চেকসাম |

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/tq.linux.amd64
chmod +x tq.linux.amd64
sudo mv tq.linux.amd64 /usr/local/bin/tq
tq --version
```

চেকসাম যাচাই:

```bash
curl -fsSLO https://github.com/raidkon-world/tq/releases/latest/download/SHA256SUMS
sha256sum -c SHA256SUMS
```

## সোর্স থেকে বিল্ড

প্রয়োজনীয়তা:

- Go 1.27 বা নতুন
- `gcc` এবং `make`
- `third_party/jq-1.8.1.tar.gz`-এ অন্তর্ভুক্ত jq সোর্স

```bash
git clone https://github.com/raidkon-world/tq.git
cd tq
make
./bin/tq --help
```

`make` `libjq` কে `.deps/install`-এ বিল্ড করে, তারপর CGO দিয়ে `tq` বিল্ড করে।

## আনইনস্টল

```bash
sudo rm -f /usr/local/bin/tq
rm -f "$HOME/.local/bin/tq"
```

Windows:

```bat
del "%LOCALAPPDATA%\tq\tq.exe"
```
