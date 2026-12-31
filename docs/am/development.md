# ልማት፣ ሙከራዎች እና ልቀቶች

## የማከማቻ አቀማመጥ

```text
cmd/tq/                 የCLI መግቢያ ነጥብ
internal/cli/           የባንዲራ ትንተና እና አሂድ ጊዜ
internal/format/        የJSON፣ TOML፣ YAML እና CSV መቀየር
internal/libjq/         ወደ libjq የCGO ድልድይ
third_party/            የተካተቱ የjq 1.8.1 ምንጮች
docs/<lang>/            በቋንቋ ሰነዶች
install.sh              የUnix ጫኝ
install.bat             የWindows ጫኝ
```

## ግንባታ

```bash
make          # libjq እና bin/tq ይገንቡ
make test     # የክፍል ሙከራዎች
make cover    # ሙከራዎች፤ ሽፋን ከ100% በታች ከሆነ ይወድቃል
make clean
```

`internal/libjq` `libjq`ን ይጠቀልላል ምክንያቱም `tq` ማጣሪያዎችን በእውነተኛው የjq ሞተር ያሂዳል። ይህ ቋንቋውን ከjq 1.8.1 ጋር ተኳሃኝ ያደርገዋል።

## ሙከራዎች

ፕሮጀክቱ የGo ጥቅሎች **100%** የመግለጫ ሽፋን ይፈልጋል:

```bash
make cover
```

CI በእያንዳንዱ push እና pull request ወደ `master` ተመሳሳይ ግብ ያሂዳል።

## ልቀቶች

የ**Release** የስራ ፍሰት በእያንዳንዱ ወደ `master` push ይሰራል:

1. ስሪቱን ከ `internal/cli/help.go` ያነባል።
2. ለዚያ ስሪት GitHub Release አስቀድሞ ካለ የቀረውን ፍሰት ይዘላል።
3. ሙከራዎችን ያሂዳል።
4. ለLinux፣ macOS እና Windows በamd64 እና arm64 የልቀት ባይነሪዎችን ይገነባል። የLinux ባይነሪዎች በAlpine Docker ይገነባሉ እና ከmusl ጋር በstatic ይገናኛሉ፣ ስለዚህ glibc አያስፈልግም።
5. ከእነዚህ ፋይሎች ጋር GitHub Release ያትማል:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## ፈቃድ

`tq` በ**MIT ፈቃድ** ይለቀቃል። ይመልከቱ [LICENSE](../../LICENSE).

`tq` jq 1.8.1ን ያካትታል፣ እሱም MIT ፈቃድ አለው። ይመልከቱ [NOTICE](../../NOTICE).
