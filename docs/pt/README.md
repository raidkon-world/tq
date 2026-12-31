# Documentação do tq

`tq` é um processador de linha de comando no estilo do [`jq`](https://jqlang.org/). Aplica um filtro **jq 1.8.1** a uma entrada estruturada e escreve o resultado na saída padrão.

Ao contrário do `jq`, o `tq` pode ler **JSON, TOML, YAML e CSV**. A linguagem de filtros, as opções e os códigos de saída seguem o jq 1.8.1. O motor é a biblioteca real `libjq`, portanto módulos, `inputs`, `halt_error`, `--stream` e outros recursos do jq comportam-se como no `jq`.

## Conteúdo

1. [Instalação](installation.md)
2. [Uso](usage.md)
3. [Referência da linha de comando](cli.md)
4. [Desenvolvimento, testes e lançamentos](development.md)

## O que o tq faz

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- A entrada padrão é JSON, como no `jq`.
- Arquivos terminados em `.toml`, `.yaml`, `.yml` ou `.csv` são detectados automaticamente.
- A saída padrão é JSON. Saídas YAML, TOML e CSV estão disponíveis por opções.
- A entrada JSON aceita comentários JSONC (`//` e `/* */`). A saída JSONC/TOML/YAML no mesmo formato mantém os comentários. `-i` edita os arquivos no próprio local.
- A linguagem de filtros é jq. Consulte o [manual do jq](https://jqlang.org/manual/) para a linguagem em si.

## Exemplos rápidos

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

## Dados do projeto

| Item | Valor |
|------|--------|
| Linguagem | Go 1.27+ with CGO |
| Motor jq | libjq 1.8.1 |
| Formatos de entrada | JSON, TOML, YAML, CSV |
| Formatos de saída | JSON (padrão), TOML, YAML, CSV |
| Licença | MIT |
| Repositório | https://github.com/raidkon-world/tq |

## Outros idiomas

Consulte o [índice da documentação](../README.md) para todas as traduções.
