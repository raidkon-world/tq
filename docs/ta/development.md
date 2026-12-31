# மேம்பாடு, சோதனைகள் மற்றும் வெளியீடுகள்

## களஞ்சிய அமைப்பு

```text
cmd/tq/                 CLI நுழைவுப் புள்ளி
internal/cli/           கொடி பாகுபடுத்தல் மற்றும் இயக்கம்
internal/format/        JSON, TOML, YAML மற்றும் CSV மாற்றம்
internal/libjq/         libjqக்கான CGO பாலம்
third_party/            உள்ளடக்கப்பட்ட jq 1.8.1 மூலங்கள்
docs/<lang>/            மொழி வாரியான ஆவணங்கள்
install.sh              Unix நிறுவி
install.bat             Windows நிறுவி
```

## உருவாக்கம்

```bash
make          # libjq மற்றும் bin/tq உருவாக்கவும்
make test     # அலகு சோதனைகள்
make cover    # சோதனைகள்; உள்ளடக்கம் 100%க்குக் கீழே இருந்தால் தோல்வி
make clean
```

`internal/libjq` `libjq`ஐ சுற்றுகிறது ஏனெனில் `tq` வடிகட்டிகளை உண்மையான jq இயந்திரத்துடன் இயக்குகிறது. இதுவே மொழியை jq 1.8.1 உடன் இணக்கமாக வைத்திருக்கிறது.

## சோதனைகள்

திட்டம் Go தொகுப்புகளின் **100%** கூற்று உள்ளடக்கத்தைக் கோருகிறது:

```bash
make cover
```

CI `master`க்கு ஒவ்வொரு push மற்றும் pull requestஇலும் அதே இலக்கை இயக்குகிறது.

## வெளியீடுகள்

**Release** பணிப்பாய்வு `master`க்கான ஒவ்வொரு push-இலும் இயங்கும்:

1. `internal/cli/help.go` இலிருந்து பதிப்பைப் படிக்கும்.
2. அந்தப் பதிப்புக்கான GitHub Release ஏற்கனவே இருந்தால் மீதியைத் தவிர்க்கும்.
3. சோதனைகளை இயக்கும்.
4. Linux, macOS மற்றும் Windowsக்கான amd64 மற்றும் arm64 வெளியீட்டு இருமங்களை உருவாக்கும். Linux இருமங்கள் Alpine Docker கொள்கலனில் உருவாக்கப்பட்டு musl உடன் நிலையாக இணைக்கப்படுகின்றன, எனவே glibc தேவையில்லை.
5. இந்தக் கோப்புகளுடன் GitHub Release வெளியிடும்:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## உரிமம்

`tq` **MIT உரிமம்** கீழ் வெளியிடப்படுகிறது. பார்க்கவும் [LICENSE](../../LICENSE).

`tq` jq 1.8.1ஐ உள்ளடக்குகிறது, அதுவும் MIT உரிமம். பார்க்கவும் [NOTICE](../../NOTICE).
