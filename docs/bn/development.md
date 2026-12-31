# উন্নয়ন, পরীক্ষা ও রিলিজ

## রিপোজিটরি বিন্যাস

```text
cmd/tq/                 CLI প্রবেশবিন্দু
internal/cli/           ফ্ল্যাগ পার্সিং ও রানটাইম
internal/format/        JSON, TOML, YAML ও CSV রূপান্তর
internal/libjq/         libjq-এ CGO সেতু
third_party/            অন্তর্ভুক্ত jq 1.8.1 সোর্স
docs/<lang>/            ভাষা অনুযায়ী নথি
install.sh              Unix ইনস্টলার
install.bat             Windows ইনস্টলার
```

## বিল্ড

```bash
make          # libjq ও bin/tq বিল্ড করুন
make test     # ইউনিট পরীক্ষা
make cover    # পরীক্ষা; কভারেজ ১০০%-এর নিচে হলে ব্যর্থ
make clean
```

`internal/libjq` `libjq` কে মোড়ে কারণ `tq` ফিল্টার আসল jq ইঞ্জিন দিয়ে চালায়। এটাই ভাষাকে jq 1.8.1-এর সাথে সামঞ্জস্যপূর্ণ রাখে।

## পরীক্ষা

প্রকল্প Go প্যাকেজের **১০০%** স্টেটমেন্ট কভারেজ চায়:

```bash
make cover
```

CI `master`-এ প্রতিটি push ও pull request-এ একই লক্ষ্য চালায়।

## রিলিজ

**Release** ওয়ার্কফ্লো `master`-এ প্রতিটি push-এ চলে:

1. `internal/cli/help.go` থেকে সংস্করণ পড়ে।
2. সেই সংস্করণের GitHub Release আগে থেকে থাকলে বাকি ধাপ এড়িয়ে যায়।
3. পরীক্ষা চালায়।
4. Linux, macOS ও Windows-এর amd64 ও arm64-এর জন্য রিলিজ বাইনারি বিল্ড করে। Linux বাইনারি Alpine Docker কন্টেইনারে তৈরি হয় এবং musl-এর সাথে স্ট্যাটিক লিঙ্ক হয়, তাই glibc লাগে না।
5. এই ফাইলসহ GitHub Release প্রকাশ করে:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## লাইসেন্স

`tq` **MIT লাইসেন্স**-এর অধীনে প্রকাশিত। দেখুন [LICENSE](../../LICENSE).

`tq` jq 1.8.1 অন্তর্ভুক্ত করে, যাও MIT লাইসেন্সপ্রাপ্ত। দেখুন [NOTICE](../../NOTICE).
