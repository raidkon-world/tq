# التطوير والاختبارات والإصدارات

## هيكل المستودع

```text
cmd/tq/                 نقطة دخول واجهة الأوامر
internal/cli/           تحليل الخيارات والتشغيل
internal/format/        تحويل JSON وTOML وYAML وCSV
internal/libjq/         جسر CGO إلى libjq
third_party/            مصادر jq 1.8.1 المضمّنة
docs/<lang>/            التوثيق حسب اللغة
install.sh              مثبّت Unix
install.bat             مثبّت Windows
```

## البناء

```bash
make          # بناء libjq و bin/tq
make test     # اختبارات الوحدة
make cover    # اختبارات؛ يفشل إذا كانت التغطية دون 100%
make clean
```

يلف `internal/libjq` مكتبة `libjq` لأن `tq` ينفّذ المرشّحات بمحرّك jq الحقيقي. هذا ما يبقي اللغة متوافقة مع jq 1.8.1.

## الاختبارات

يتطلب المشروع تغطية عبارات بنسبة **100%** لحزم Go:

```bash
make cover
```

يشغّل CI الهدف نفسه عند كل دفع وطلب سحب إلى `master`.

## الإصدارات

يعمل سير عمل **Release** عند كل دفع إلى `master`:

1. يقرأ الإصدار من `internal/cli/help.go`.
2. يتجاوز بقية السير إذا كان GitHub Release لهذا الإصدار موجوداً مسبقاً.
3. يشغّل الاختبارات.
4. يبني ملفات تنفيذية للإصدار لأنظمة Linux وmacOS وWindows على amd64 وarm64. تُبنى ملفات Linux في حاوية Alpine عبر Docker وتُربط ربطاً ساكناً مع musl، لذلك لا حاجة إلى glibc.
5. ينشر GitHub Release يتضمن:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## الرخصة

يُصدر `tq` بموجب **رخصة MIT**. انظر [LICENSE](../../LICENSE).

يضمّن `tq` الإصدار jq 1.8.1، وهو أيضاً برخصة MIT. انظر [NOTICE](../../NOTICE).
