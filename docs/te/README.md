# tq పత్రాలు

`tq` [`jq`](https://jqlang.org/) శైలిలోని కమాండ్-లైన్ ప్రాసెసర్. ఇది నిర్మాణాత్మక ఇన్‌పుట్‌పై **jq 1.8.1** ఫిల్టర్‌ను వర్తింపజేసి ఫలితాన్ని ప్రామాణిక అవుట్‌పుట్‌కు రాస్తుంది.

`jq` కాకుండా, `tq` **JSON, TOML, YAML మరియు CSV** చదవగలదు. ఫిల్టర్ భాష, ఫ్లాగ్‌లు మరియు ఎగ్జిట్ కోడ్‌లు jq 1.8.1ను అనుసరిస్తాయి. ఇంజిన్ నిజమైన `libjq` లైబ్రరీ, కాబట్టి మాడ్యూల్స్, `inputs`, `halt_error`, `--stream` మరియు ఇతర jq లక్షణాలు `jq`లో లాగే పనిచేస్తాయి.

## విషయసూచిక

1. [ఇన్‌స్టాలేషన్](installation.md)
2. [వినియోగం](usage.md)
3. [కమాండ్-లైన్ సూచిక](cli.md)
4. [అభివృద్ధి, పరీక్షలు మరియు విడుదలలు](development.md)

## tq ఏమి చేస్తుంది

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- డిఫాల్ట్ ఇన్‌పుట్ JSON, `jq` లాగే.
- `.toml`, `.yaml`, `.yml` లేదా `.csv`తో ముగిసే ఫైళ్లు స్వయంచాలకంగా గుర్తించబడతాయి.
- డిఫాల్ట్ అవుట్‌పుట్ JSON. YAML, TOML మరియు CSV అవుట్‌పుట్ ఫ్లాగ్‌ల ద్వారా అందుబాటులో ఉన్నాయి.
- JSON ఇన్‌పుట్ JSONC వ్యాఖ్యలను (`//` మరియు `/* */`) అంగీకరిస్తుంది. అదే ఫార్మాట్ JSONC/TOML/YAML అవుట్‌పుట్ వ్యాఖ్యలను ఉంచుతుంది. `-i` ఫైళ్లను అక్కడే సవరిస్తుంది.
- ఫిల్టర్ భాష jq. భాష కోసం [jq మాన్యువల్](https://jqlang.org/manual/) చూడండి.

## త్వరిత ఉదాహరణలు

```bash
echo '[3, 1, 4, 1, 5]' | tq -c 'map(select(. > 2))'
# [3,4,5]

tq -c '.name' config.toml
tq -c '.database.host' values.yaml
tq -c 'map(.price | tonumber) | add' prices.csv

tq --yaml-input --yaml-output '.items[]' < data.yaml
tq --toml-input '.database.host' config.toml
tq --csv-input -c 'map(.price | tonumber) | add' prices.csv
```

## ప్రాజెక్ట్ వివరాలు

| అంశం | విలువ |
|------|--------|
| భాష | Go 1.27+ with CGO |
| jq ఇంజిన్ | libjq 1.8.1 |
| ఇన్‌పుట్ ఫార్మాట్‌లు | JSON, TOML, YAML, CSV |
| అవుట్‌పుట్ ఫార్మాట్‌లు | JSON (డిఫాల్ట్), TOML, YAML, CSV |
| లైసెన్స్ | MIT |
| రిపోజిటరీ | https://github.com/raidkon-world/tq |

## ఇతర భాషలు

అన్ని అనువాదాల కోసం [పత్రాల సూచిక](../README.md) చూడండి.
