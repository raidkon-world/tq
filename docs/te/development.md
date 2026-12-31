# అభివృద్ధి, పరీక్షలు మరియు విడుదలలు

## రిపోజిటరీ నిర్మాణం

```text
cmd/tq/                 CLI ప్రవేశ బిందువు
internal/cli/           ఫ్లాగ్ పార్సింగ్ మరియు రన్‌టైమ్
internal/format/        JSON, TOML, YAML మరియు CSV మార్పిడి
internal/libjq/         libjqకు CGO వంతెన
third_party/            చేర్చిన jq 1.8.1 సోర్స్‌లు
docs/<lang>/            భాష వారీగా పత్రాలు
install.sh              Unix ఇన్‌స్టాలర్
install.bat             Windows ఇన్‌స్టాలర్
```

## బిల్డ్

```bash
make          # libjq మరియు bin/tq నిర్మించండి
make test     # యూనిట్ పరీక్షలు
make cover    # పరీక్షలు; కవరేజ్ 100% కంటే తక్కువైతే విఫలం
make clean
```

`internal/libjq` `libjq`ను చుట్టుతుంది ఎందుకంటే `tq` ఫిల్టర్‌లను నిజమైన jq ఇంజిన్‌తో నడుపుతుంది. ఇదే భాషను jq 1.8.1తో అనుకూలంగా ఉంచుతుంది.

## పరీక్షలు

ప్రాజెక్ట్ Go ప్యాకేజీల **100%** స్టేట్‌మెంట్ కవరేజ్ కోరుతుంది:

```bash
make cover
```

CI `master`కు ప్రతి push మరియు pull requestపై అదే లక్ష్యాన్ని నడుపుతుంది.

## విడుదలలు

**Release** వర్క్‌ఫ్లో `master`కి ప్రతి push వద్ద నడుస్తుంది:

1. `internal/cli/help.go` నుండి వెర్షన్ చదువుతుంది.
2. ఆ వెర్షన్‌కు GitHub Release ఇప్పటికే ఉంటే మిగిలినవి దాటవేస్తుంది.
3. పరీక్షలు నడుపుతుంది.
4. Linux, macOS మరియు Windows కోసం amd64 మరియు arm64 విడుదల బైనరీలను నిర్మిస్తుంది. Linux బైనరీలు Alpine Docker కంటైనర్‌లో నిర్మించబడి muslతో స్టాటిక్‌గా లింక్ చేయబడతాయి, కాబట్టి glibc అవసరం లేదు.
5. ఈ ఫైళ్లతో GitHub Release ప్రచురిస్తుంది:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## లైసెన్స్

`tq` **MIT లైసెన్స్** కింద విడుదలైంది. చూడండి [LICENSE](../../LICENSE).

`tq` jq 1.8.1ను పొందుపరుస్తుంది, అది కూడా MIT లైసెన్స్. చూడండి [NOTICE](../../NOTICE).
