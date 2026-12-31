# Bayani na layin umarni

`tq --help` yana buga cikakken jerin zaɓuɓɓuka. Zaɓuɓɓuka sun dace da jq 1.8.1, tare da tutocin tsari.

## Zaɓuɓɓukan da suka dace da jq

| Zaɓi | Bayani |
|--------|-------------|
| `-n`, `--null-input` | Yi amfani da `null` a matsayin ƙimar shigarwa ɗaya kawai. |
| `-R`, `--raw-input` | Karanta kowane layin shigarwa a matsayin kirtani. |
| `-s`, `--slurp` | Karanta duk shigarwa cikin jeri ɗaya. |
| `-c`, `--compact-output` | JSON mai taƙaitawa maimakon JSON mai kyau. |
| `-r`, `--raw-output` | Rubuta kirtani ba tare da ƙididdiga ba. |
| `--raw-output0` | Kamar `-r`, kuma ƙare kowace ƙima da NUL. |
| `-j`, `--join-output` | Kamar `-r`, ba tare da sabon layi bayan kowace ƙima ba. |
| `-a`, `--ascii-output` | Tsere haruffan da ba ASCII ba. |
| `-S`, `--sort-keys` | Tsara maɓallan abu a fitarwa. |
| `-C`, `--color-output` | Launi JSON ko da ba tasha ba. |
| `-M`, `--monochrome-output` | Kashe launi. |
| `--tab` | Shigar da tab. |
| `--indent n` | Shigar da sarari `n` (`-1` yana nufin tab, matsakaici `7`). |
| `--unbuffered` | Wanke bayan kowace ƙimar fitarwa. |
| `--stream` | Bincika shigarwa a salon rafi. |
| `--stream-errors` | Kamar `--stream`, kuma bayar da rahoton kurakuran bincike a matsayin jeraye. |
| `--seq` | Yi amfani da `application/json-seq` (JSON da RS ya raba). |
| `-f`, `--from-file` | Karanta tacewa daga fayil. |
| `-L`, `--library-path dir` | Nemo kayayyaki a cikin kundin `dir`. |
| `--arg name value` | Ɗaure `$name` zuwa kirtani. |
| `--argjson name value` | Ɗaure `$name` zuwa ƙimar JSON. |
| `--slurpfile name file` | Ɗaure `$name` zuwa jerin ƙimar JSON daga `file`. |
| `--rawfile name file` | Ɗaure `$name` zuwa abubuwan ɗanye na `file`. |
| `--args` | Sauran muhawara sun zama kirtanin `$ARGS.positional`. |
| `--jsonargs` | Sauran muhawara sun zama ƙimar JSON na `$ARGS.positional`. |
| `-e`, `--exit-status` | Saita lambar fita daga ƙimar fitarwa ta ƙarshe. |
| `-b`, `--binary` | An karɓa don daidaito da jq. |
| `-V`, `--version` | Buga sigar. |
| `--build-configuration` | Buga bayanan gini. |
| `-h`, `--help` | Buga taimako. |
| `--` | Dakatar da binciken zaɓi. |
| `--run-tests [file]` | Gudanar da tsarin jerin gwajin jq. |

Muhawarar da aka sanya suna kuma suna samuwa a matsayin `$ARGS.named`. Muhawarar matsayi sune `$ARGS.positional`.

## Zaɓuɓɓukan tsarin tq

| Zaɓi | Bayani |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv`, ko `auto` (tsoho). |
| `--output-format f` | `json` (tsoho), `toml`, `yaml`, ko `csv`. |
| `--toml-input` | Daidai da `--input-format toml`. |
| `--yaml-input` | Daidai da `--input-format yaml`. |
| `--csv-input` | Daidai da `--input-format csv`. |
| `--toml-output` | Daidai da `--output-format toml`. |
| `--yaml-output` | Daidai da `--output-format yaml`. |
| `--csv-output` | Daidai da `--output-format csv`. |
| `--csv-no-header` | Ɗauki CSV a matsayin jeraye maimakon abubuwa. |
| `-i`, `--in-place` | Yana sake rubuta fayilolin shigarwa. Fitarwar JSONC/TOML/YAML mai iri ɗaya tana riƙe sharhi. |

## Yanayi

| Mai canji | Ma'ana |
|----------|---------|
| `JQ_COLORS` | Tsarin launi da libjq ke amfani da shi, tsari iri ɗaya da jq. |
| `NO_COLOR` | Idan an saita kuma ba fanko ba, kashe launi sai dai idan an ba da `-C`. |

## Siga

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
