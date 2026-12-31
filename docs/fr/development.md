# Développement, tests et publications

## Organisation du dépôt

```text
cmd/tq/                 Point d’entrée CLI
internal/cli/           Analyse des options et exécution
internal/format/        Conversion JSON, TOML, YAML et CSV
internal/libjq/         Pont CGO vers libjq
third_party/            Sources jq 1.8.1 fournies
docs/<lang>/            Documentation par langue
install.sh              Installateur Unix
install.bat             Installateur Windows
```

## Compilation

```bash
make          # compiler libjq et bin/tq
make test     # tests unitaires
make cover    # tests ; échoue si la couverture est inférieure à 100 %
make clean
```

`internal/libjq` encapsule `libjq` parce que `tq` exécute les filtres avec le vrai moteur jq. C’est ce qui garde le langage compatible avec jq 1.8.1.

## Tests

Le projet exige une couverture d’instructions de **100 %** des paquets Go :

```bash
make cover
```

La CI exécute la même cible à chaque push et pull request vers `master`.

## Publications

Le workflow **Release** s’exécute à chaque push vers `master` :

1. Lit la version dans `internal/cli/help.go`.
2. Ignore le reste si une GitHub Release existe déjà pour cette version.
3. Exécute les tests.
4. Compile les binaires de publication pour Linux, macOS et Windows en amd64 et arm64. Les binaires Linux sont compilés dans un conteneur Docker Alpine et liés statiquement à musl, donc glibc n’est pas requis.
5. Publie une GitHub Release avec :
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Licence

`tq` est publié sous **licence MIT**. Voir [LICENSE](../../LICENSE).

`tq` intègre jq 1.8.1, également sous licence MIT. Voir [NOTICE](../../NOTICE).
