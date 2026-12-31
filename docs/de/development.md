# Entwicklung, Tests und Releases

## Repository-Aufbau

```text
cmd/tq/                 CLI-Einstiegspunkt
internal/cli/           Optionsauswertung und Laufzeit
internal/format/        JSON-, TOML-, YAML- und CSV-Umwandlung
internal/libjq/         CGO-Brücke zu libjq
third_party/            Mitgelieferte jq-1.8.1-Quellen
docs/<lang>/            Dokumentation nach Sprache
install.sh              Unix-Installer
install.bat             Windows-Installer
```

## Build

```bash
make          # libjq und bin/tq bauen
make test     # Unit-Tests
make cover    # Tests; schlägt fehl, wenn die Abdeckung unter 100 % liegt
make clean
```

`internal/libjq` kapselt `libjq`, weil `tq` Filter mit der echten jq-Engine ausführt. Das hält die Sprache kompatibel mit jq 1.8.1.

## Tests

Das Projekt verlangt **100 %** Anweisungsabdeckung der Go-Pakete:

```bash
make cover
```

CI führt dasselbe Ziel bei jedem Push und Pull Request nach `master` aus.

## Releases

Der **Release**-Workflow läuft bei jedem Push nach `master`:

1. Liest die Version aus `internal/cli/help.go`.
2. Überspringt den Rest, wenn für diese Version bereits ein GitHub Release existiert.
3. Führt die Tests aus.
4. Baut Release-Binärdateien für Linux, macOS und Windows auf amd64 und arm64. Linux-Binärdateien werden in einem Alpine-Docker-Container gebaut und statisch gegen musl gelinkt, daher ist kein glibc nötig.
5. Veröffentlicht ein GitHub Release mit:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Lizenz

`tq` steht unter der **MIT-Lizenz**. Siehe [LICENSE](../../LICENSE).

`tq` enthält jq 1.8.1, das ebenfalls MIT-lizenziert ist. Siehe [NOTICE](../../NOTICE).
