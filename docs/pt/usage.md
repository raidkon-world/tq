# Uso

## Sinopse

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Se nenhum filtro for dado e a entrada padrão não for um terminal, o `tq` usa `.`.

## JSON, o formato padrão

O `tq` lê um fluxo de valores JSON, da mesma forma que o `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

A análise JSON usa o analisador do jq, incluindo extensões como `NaN` e `Infinity` (ambos se tornam `null` após conversão para números IEEE, como no jq).

A entrada JSON também pode conter comentários JSONC (`//` e `/* */`). Cadeias como `"http://example.com"` permanecem inalteradas. Quando a saída JSON mantém o documento original, esses comentários são preservados:

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML e CSV

Quando o nome do arquivo termina em `.toml`, `.yaml`, `.yml` ou `.csv`, o `tq` seleciona esse formato automaticamente:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Para a entrada padrão, defina o formato explicitamente:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Ou use `--input-format json|toml|yaml|csv|auto`.

### Regras de CSV

- Por padrão, a primeira linha é tratada como cabeçalho. Cada linha seguinte torna-se um objeto.
- `--csv-no-header` lê o CSV como um arranjo de arranjos.
- Os campos CSV são cadeias. Converta-os no filtro, por exemplo com `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Valores YAML e TOML

- Documentos YAML são convertidos para o modelo de dados do jq. Vários documentos YAML tornam-se várias entradas jq.
- Tabelas TOML tornam-se objetos. Datas e horas TOML tornam-se cadeias RFC 3339.
- Quando a saída permanece no mesmo formato TOML ou YAML, `tq` reescreve o documento original e mantém os comentários.

## Formatos de saída

A saída padrão é JSON formatado, a menos que `-c` esteja definido.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- A saída TOML exige que cada resultado seja um objeto.
- A saída CSV exige que cada resultado seja um arranjo. Arranjos de objetos escrevem uma linha de cabeçalho a menos que `--csv-no-header` esteja definido.
- A saída TOML e YAML no mesmo formato mantém os comentários do documento de entrada.
- Os comentários JSONC são mantidos quando JSON é reescrito como JSON. `-c` ainda escreve JSON compacto sem comentários.

## Edição no próprio local

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` escreve cada arquivo por meio de um arquivo temporário e depois substitui o original. Se o filtro falhar, o arquivo original permanece inalterado. Com `-i`, o formato de saída padrão segue o formato do arquivo, de modo que um arquivo `.json` continua JSON e um arquivo `.toml` continua TOML.

## Filtros

O filtro é um programa jq. Padrões comuns:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Coloque o filtro entre aspas para que o shell não expanda `|`, `*` ou espaços.

## Arquivos e entrada padrão

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Se nenhum arquivo for dado, o `tq` lê a entrada padrão.

## Texto bruto

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Estado de saída

| Código | Significado |
|------|---------|
| 0 | Sucesso |
| 1 | `-e` e a última saída foi `false` ou `null` |
| 2 | Erro de uso ou do sistema |
| 3 | Erro de compilação do filtro |
| 4 | `-e` e nenhuma saída foi produzida |
| 5 | Erro de análise ou de execução |

`halt` e `halt_error` usam os mesmos códigos que o jq.
