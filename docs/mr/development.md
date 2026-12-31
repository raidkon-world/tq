# विकास, चाचण्या आणि रिलीझ

## रेपॉझिटरी रचना

```text
cmd/tq/                 CLI प्रवेशबिंदू
internal/cli/           फ्लॅग पार्सिंग आणि रनटाइम
internal/format/        JSON, TOML, YAML आणि CSV रूपांतर
internal/libjq/         libjq साठी CGO पूल
third_party/            समाविष्ट jq 1.8.1 स्रोत
docs/<lang>/            भाषेनुसार दस्तऐवज
install.sh              Unix इंस्टॉलर
install.bat             Windows इंस्टॉलर
```

## बिल्ड

```bash
make          # libjq आणि bin/tq बिल्ड करा
make test     # युनिट चाचण्या
make cover    # चाचण्या; कव्हरेज 100% पेक्षा कमी असल्यास अयशस्वी
make clean
```

`internal/libjq` `libjq` ला गुंडाळतो कारण `tq` फिल्टर खऱ्या jq इंजिनने चालवतो. हेच भाषा jq 1.8.1 शी सुसंगत ठेवते.

## चाचण्या

प्रकल्प Go पॅकेजेसचे **100%** स्टेटमेंट कव्हरेज मागतो:

```bash
make cover
```

CI `master` वर प्रत्येक push आणि pull request वर तोच लक्ष्य चालवतो.

## रिलीझ

**Release** वर्कफ्लो `master` वरील प्रत्येक push वर चालतो:

1. `internal/cli/help.go` मधून आवृत्ती वाचतो.
2. त्या आवृत्तीचा GitHub Release आधीच असल्यास उर्वरित टप्पे वगळतो.
3. चाचण्या चालवतो.
4. Linux, macOS आणि Windows साठी amd64 आणि arm64 रिलीझ बायनरी बिल्ड करतो. Linux बायनरी Alpine Docker कंटेनरमध्ये तयार होतात आणि musl सोबत स्टॅटिक लिंक होतात, त्यामुळे glibc लागत नाही.
5. या फाइल्ससह GitHub Release प्रकाशित करतो:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## परवाना

`tq` **MIT परवाना** अंतर्गत प्रकाशित आहे. पहा [LICENSE](../../LICENSE).

`tq` jq 1.8.1 समाविष्ट करतो, जोही MIT परवानाधारक आहे. पहा [NOTICE](../../NOTICE).
