# Desenvolvimento, testes e lançamentos

## Estrutura do repositório

```text
cmd/tq/                 Ponto de entrada da CLI
internal/cli/           Análise de opções e execução
internal/format/        Conversão de JSON, TOML, YAML e CSV
internal/libjq/         Ponte CGO para libjq
third_party/            Fontes do jq 1.8.1 incluídas
docs/<lang>/            Documentação por idioma
install.sh              Instalador Unix
install.bat             Instalador Windows
```

## Compilação

```bash
make          # compilar libjq e bin/tq
make test     # testes unitários
make cover    # testes; falha se a cobertura for inferior a 100%
make clean
```

`internal/libjq` envolve `libjq` porque o `tq` executa filtros com o motor real do jq. Isso mantém a linguagem compatível com o jq 1.8.1.

## Testes

O projeto exige cobertura de instruções de **100%** dos pacotes Go:

```bash
make cover
```

A CI executa o mesmo alvo em cada push e pull request para `master`.

## Lançamentos

O fluxo **Release** é executado em cada push para `master`:

1. Lê a versão em `internal/cli/help.go`.
2. Ignora o restante se já existir um GitHub Release para essa versão.
3. Executa os testes.
4. Compila binários de lançamento para Linux, macOS e Windows em amd64 e arm64. Os binários Linux são compilados num contentor Docker Alpine e ligados estaticamente ao musl, por isso não precisam de glibc.
5. Publica um GitHub Release com:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Licença

O `tq` é lançado sob a **licença MIT**. Veja [LICENSE](../../LICENSE).

O `tq` incorpora o jq 1.8.1, que também tem licença MIT. Veja [NOTICE](../../NOTICE).
