# Referência da linha de comando

`tq --help` imprime a lista completa de opções. As opções coincidem com o jq 1.8.1, mais as de formato.

## Opções compatíveis com jq

| Opção | Descrição |
|--------|-------------|
| `-n`, `--null-input` | Usar `null` como único valor de entrada. |
| `-R`, `--raw-input` | Ler cada linha de entrada como uma cadeia. |
| `-s`, `--slurp` | Ler todas as entradas em um único arranjo. |
| `-c`, `--compact-output` | JSON compacto em vez de JSON formatado. |
| `-r`, `--raw-output` | Escrever cadeias sem aspas. |
| `--raw-output0` | Como `-r`, e terminar cada valor com NUL. |
| `-j`, `--join-output` | Como `-r`, sem nova linha após cada valor. |
| `-a`, `--ascii-output` | Escapar caracteres não ASCII. |
| `-S`, `--sort-keys` | Ordenar as chaves dos objetos na saída. |
| `-C`, `--color-output` | Colorir JSON mesmo fora de um terminal. |
| `-M`, `--monochrome-output` | Desativar a cor. |
| `--tab` | Indentar com tabulações. |
| `--indent n` | Indentar com `n` espaços (`-1` significa tabulações, máximo `7`). |
| `--unbuffered` | Descarregar o buffer após cada valor de saída. |
| `--stream` | Analisar a entrada em modo de fluxo. |
| `--stream-errors` | Como `--stream`, e relatar erros de análise como arranjos. |
| `--seq` | Usar `application/json-seq` (JSON separado por RS). |
| `-f`, `--from-file` | Ler o filtro a partir de um arquivo. |
| `-L`, `--library-path dir` | Procurar módulos no diretório `dir`. |
| `--arg name value` | Vincular `$name` a uma cadeia. |
| `--argjson name value` | Vincular `$name` a um valor JSON. |
| `--slurpfile name file` | Vincular `$name` a um arranjo de valores JSON de `file`. |
| `--rawfile name file` | Vincular `$name` ao conteúdo bruto de `file`. |
| `--args` | Os argumentos restantes tornam-se cadeias de `$ARGS.positional`. |
| `--jsonargs` | Os argumentos restantes tornam-se valores JSON de `$ARGS.positional`. |
| `-e`, `--exit-status` | Definir o código de saída a partir do último valor de saída. |
| `-b`, `--binary` | Aceito por compatibilidade com jq. |
| `-V`, `--version` | Imprimir a versão. |
| `--build-configuration` | Imprimir informações de compilação. |
| `-h`, `--help` | Imprimir a ajuda. |
| `--` | Parar a análise de opções. |
| `--run-tests [file]` | Executar o formato da suíte de testes do jq. |

Argumentos nomeados também estão disponíveis como `$ARGS.named`. Os posicionais são `$ARGS.positional`.

## Opções de formato do tq

| Opção | Descrição |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv` ou `auto` (padrão). |
| `--output-format f` | `json` (padrão), `toml`, `yaml` ou `csv`. |
| `--toml-input` | Igual a `--input-format toml`. |
| `--yaml-input` | Igual a `--input-format yaml`. |
| `--csv-input` | Igual a `--input-format csv`. |
| `--toml-output` | Igual a `--output-format toml`. |
| `--yaml-output` | Igual a `--output-format yaml`. |
| `--csv-output` | Igual a `--output-format csv`. |
| `--csv-no-header` | Tratar CSV como arranjos em vez de objetos. |
| `-i`, `--in-place` | Reescreve os arquivos de entrada. A saída JSONC/TOML/YAML no mesmo formato mantém os comentários. |

## Ambiente

| Variável | Significado |
|----------|---------|
| `JQ_COLORS` | Esquema de cores usado pelo libjq, mesmo formato do jq. |
| `NO_COLOR` | Se definida e não vazia, desativa a cor a menos que `-C` seja dado. |

## Versão

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
