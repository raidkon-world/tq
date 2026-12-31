# विकास, परीक्षण और रिलीज़

## रिपॉज़िटरी संरचना

```text
cmd/tq/                 CLI प्रवेश बिंदु
internal/cli/           फ़्लैग पार्सिंग और रनटाइम
internal/format/        JSON, TOML, YAML और CSV रूपांतरण
internal/libjq/         libjq के लिए CGO सेतु
third_party/            शामिल jq 1.8.1 स्रोत
docs/<lang>/            भाषा के अनुसार दस्तावेज़
install.sh              Unix इंस्टॉलर
install.bat             Windows इंस्टॉलर
```

## निर्माण

```bash
make          # libjq और bin/tq बनाएँ
make test     # इकाई परीक्षण
make cover    # परीक्षण; कवरेज 100% से कम हो तो विफल
make clean
```

`internal/libjq` `libjq` को लपेटता है क्योंकि `tq` फ़िल्टर वास्तविक jq इंजन से चलाता है। यही भाषा को jq 1.8.1 के साथ संगत रखता है।

## परीक्षण

परियोजना Go पैकेजों का **100%** कथन कवरेज माँगती है:

```bash
make cover
```

CI `master` पर प्रत्येक push और pull request पर वही लक्ष्य चलाता है।

## रिलीज़

**Release** वर्कफ़्लो `master` पर हर push पर चलता है:

1. `internal/cli/help.go` से संस्करण पढ़ता है।
2. यदि उस संस्करण का GitHub Release पहले से मौजूद है, तो बाकी चरण छोड़ देता है।
3. परीक्षण चलाता है।
4. Linux, macOS और Windows के amd64 और arm64 के लिए रिलीज़ बाइनरी बनाता है। Linux बाइनरी Alpine Docker कंटेनर में बनती हैं और musl के साथ स्टैटिक लिंक होती हैं, इसलिए glibc आवश्यक नहीं है।
5. इन फ़ाइलों के साथ GitHub Release प्रकाशित करता है:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## लाइसेंस

`tq` **MIT लाइसेंस** के अंतर्गत जारी है। देखें [LICENSE](../../LICENSE).

`tq` jq 1.8.1 एम्बेड करता है, जो भी MIT लाइसेंस प्राप्त है। देखें [NOTICE](../../NOTICE).
