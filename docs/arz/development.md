# التطوير والاختبارات والإصدارات

## هيكل المستودع

```text
cmd/tq/                 نقطة دخول واجهة الأوامر
internal/cli/           تحليل الخيارات والتشغيل
internal/format/        تحويل JSON وTOML وYAML وCSV
internal/libjq/         جسر CGO لـ libjq
third_party/            مصادر jq 1.8.1 المضمّنة
docs/<lang>/            التوثيق حسب اللغة
install.sh              مثبّت Unix
install.bat             مثبّت Windows
```

## البناء

```bash
make          # بناء libjq و bin/tq
make test     # اختبارات الوحدة
make cover    # اختبارات؛ بيفشل لو التغطية أقل من 100%
make clean
```

`internal/libjq` بيلف `libjq` لأن `tq` بينفّذ الفلاتر بمحرّك jq الحقيقي. ده اللي بيخلّي اللغة متوافقة مع jq 1.8.1.

## الاختبارات

المشروع محتاج تغطية عبارات **100%** لحزم Go:

```bash
make cover
```

CI بيشغّل نفس الهدف مع كل push وpull request لـ `master`.

## الإصدارات

سير عمل **Release** بيشتغل مع كل push على `master`:

1. بيقرا الإصدار من `internal/cli/help.go`.
2. بيتخطى باقي السير لو GitHub Release للإصدار ده موجود قبل كده.
3. بيشغّل الاختبارات.
4. بيبني ملفات تنفيذية للإصدار لـ Linux وmacOS وWindows على amd64 وarm64. ملفات Linux بتتبني في حاوية Alpine عن طريق Docker وبتتربط static مع musl، علشان كده مش محتاجة glibc.
5. بينشر GitHub Release فيه:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## الرخصة

`tq` بيتنشر تحت **رخصة MIT**. شوف [LICENSE](../../LICENSE).

`tq` بيدمج jq 1.8.1، وهو كمان برخصة MIT. شوف [NOTICE](../../NOTICE).
