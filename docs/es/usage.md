# Uso

## Sinopsis

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Si no se indica un filtro y la entrada estándar no es un terminal, `tq` usa `.`.

## JSON, el formato predeterminado

`tq` lee un flujo de valores JSON, igual que `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

El análisis JSON usa el analizador de jq, incluidas extensiones como `NaN` e `Infinity` (ambos se convierten en `null` tras pasar a números IEEE, igual que jq).

## TOML, YAML y CSV

Cuando el nombre de archivo termina en `.toml`, `.yaml`, `.yml` o `.csv`, `tq` selecciona ese formato automáticamente:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Para la entrada estándar, indique el formato de forma explícita:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

O use `--input-format json|toml|yaml|csv|auto`.

### Reglas de CSV

- De forma predeterminada, la primera fila se trata como encabezado. Cada fila siguiente se convierte en un objeto.
- `--csv-no-header` lee el CSV como un arreglo de arreglos.
- Los campos CSV son cadenas. Conviértalos en el filtro, por ejemplo con `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Valores YAML y TOML

- Los documentos YAML se convierten al modelo de datos de jq. Varios documentos YAML se convierten en varias entradas jq.
- Las tablas TOML se convierten en objetos. Las fechas y horas TOML se convierten en cadenas RFC 3339.
- El orden de las claves de objetos TOML/YAML no está garantizado tras la conversión.

## Formatos de salida

La salida predeterminada es JSON con formato, salvo que se indique `-c`.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- La salida TOML exige que cada resultado sea un objeto.
- La salida CSV exige que cada resultado sea un arreglo. Los arreglos de objetos escriben una fila de encabezado salvo que se indique `--csv-no-header`.

## Filtros

El filtro es un programa jq. Patrones habituales:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Cite el filtro para que el intérprete no expanda `|`, `*` ni los espacios.

## Archivos y entrada estándar

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Si no se indican archivos, `tq` lee la entrada estándar.

## Texto sin formato

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Estado de salida

| Código | Significado |
|------|---------|
| 0 | Éxito |
| 1 | `-e` y la última salida fue `false` o `null` |
| 2 | Error de uso o del sistema |
| 3 | Error de compilación del filtro |
| 4 | `-e` y no se produjo ninguna salida |
| 5 | Error de análisis o de ejecución |

`halt` y `halt_error` usan los mismos códigos que jq.
