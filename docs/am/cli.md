# የትዕዛዝ መስመር ማጣቀሻ

`tq --help` ሙሉ የአማራጭ ዝርዝር ያትማል። አማራጮች ከjq 1.8.1 ጋር ይዛመዳሉ፣ ከቅርጸት ባንዲራዎች ጋር።

## ከjq ጋር ተኳሃኝ አማራጮች

| አማራጭ | መግለጫ |
|--------|-------------|
| `-n`, `--null-input` | `null`ን እንደ ብቸኛ የግቤት እሴት ይጠቀሙ። |
| `-R`, `--raw-input` | እያንዳንዱን የግቤት መስመር እንደ ሕብረቁምፊ ያንብቡ። |
| `-s`, `--slurp` | ሁሉንም ግቤቶች ወደ አንድ ድርድር ያንብቡ። |
| `-c`, `--compact-output` | በሚያምር ሁኔታ ከታተመ JSON ይልቅ የታመቀ JSON። |
| `-r`, `--raw-output` | ሕብረቁምፊዎችን ያለ ጥቅስ ይጻፉ። |
| `--raw-output0` | እንደ `-r`፣ እና እያንዳንዱን እሴት በNUL ያጠናቅቁ። |
| `-j`, `--join-output` | እንደ `-r`፣ ከእያንዳንዱ እሴት በኋላ አዲስ መስመር ሳይኖር። |
| `-a`, `--ascii-output` | ASCII ያልሆኑ ቁምፊዎችን ያምልጡ። |
| `-S`, `--sort-keys` | በውጤት ላይ የነገር ቁልፎችን ይደርድሩ። |
| `-C`, `--color-output` | ተርሚናል ባይሆንም JSONን ቀለም ይቀቡ። |
| `-M`, `--monochrome-output` | ቀለምን ያሰናክሉ። |
| `--tab` | በታብ ያስገቡ። |
| `--indent n` | በ`n` ክፍተቶች ያስገቡ (`-1` ማለት ታብ፣ ከፍተኛ `7`)። |
| `--unbuffered` | ከእያንዳንዱ የውጤት እሴት በኋላ ያፍስሱ። |
| `--stream` | ግቤትን በፍሰት መንገድ ይተንትኑ። |
| `--stream-errors` | እንደ `--stream`፣ እና የትንተና ስህተቶችን እንደ ድርድሮች ሪፖርት ያድርጉ። |
| `--seq` | `application/json-seq` ይጠቀሙ (በRS የተለየ JSON)። |
| `-f`, `--from-file` | ማጣሪያውን ከፋይል ያንብቡ። |
| `-L`, `--library-path dir` | ሞጁሎችን በ`dir` ማውጫ ውስጥ ይፈልጉ። |
| `--arg name value` | `$name`ን ከሕብረቁምፊ ጋር ያስሩ። |
| `--argjson name value` | `$name`ን ከJSON እሴት ጋር ያስሩ። |
| `--slurpfile name file` | `$name`ን ከ`file` ከJSON እሴቶች ድርድር ጋር ያስሩ። |
| `--rawfile name file` | `$name`ን ከ`file` ጥሬ ይዘት ጋር ያስሩ። |
| `--args` | ቀሪ ክርክሮች የ`$ARGS.positional` ሕብረቁምፊዎች ይሆናሉ። |
| `--jsonargs` | ቀሪ ክርክሮች የ`$ARGS.positional` JSON እሴቶች ይሆናሉ። |
| `-e`, `--exit-status` | የመውጫ ኮድን ከመጨረሻው የውጤት እሴት ያዘጋጁ። |
| `-b`, `--binary` | ለjq ተኳሃኝነት ተቀባይነት አለው። |
| `-V`, `--version` | ስሪቱን ያትሙ። |
| `--build-configuration` | የግንባታ መረጃ ያትሙ። |
| `-h`, `--help` | እገዛ ያትሙ። |
| `--` | የአማራጭ ትንተናን ያቁሙ። |
| `--run-tests [file]` | የjq የሙከራ ስብስብ ቅርጸት ያሂዱ። |

የተሰየሙ ክርክሮች እንደ `$ARGS.named`ም ይገኛሉ። የቦታ ክርክሮች `$ARGS.positional` ናቸው።

## የtq ቅርጸት አማራጮች

| አማራጭ | መግለጫ |
|--------|-------------|
| `--input-format f` | `json`፣ `toml`፣ `yaml`፣ `csv`፣ ወይም `auto` (ነባሪ)። |
| `--output-format f` | `json` (ነባሪ)፣ `toml`፣ `yaml`፣ ወይም `csv`። |
| `--toml-input` | እንደ `--input-format toml`. |
| `--yaml-input` | እንደ `--input-format yaml`. |
| `--csv-input` | እንደ `--input-format csv`. |
| `--toml-output` | እንደ `--output-format toml`. |
| `--yaml-output` | እንደ `--output-format yaml`. |
| `--csv-output` | እንደ `--output-format csv`. |
| `--csv-no-header` | CSVን ከነገሮች ይልቅ እንደ ድርድሮች ይቁጠሩ። |
| `-i`, `--in-place` | የግቤት ፋይሎችን እንደገና ይጽፋል። ተመሳሳይ ቅርጸት ያለው የJSONC/TOML/YAML ውጤት አስተያየቶችን ይጠብቃል። |

## አካባቢ

| ተለዋዋጭ | ትርጉም |
|----------|---------|
| `JQ_COLORS` | libjq የሚጠቀመው የቀለም እቅድ፣ እንደ jq ተመሳሳይ ቅርጸት። |
| `NO_COLOR` | ከተቀመጠ እና ባዶ ካልሆነ `-C` ካልተሰጠ ቀለምን ያሰናክላል። |

## ስሪት

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
