# Documentación de tq

`tq` es un procesador de línea de comandos al estilo de [`jq`](https://jqlang.org/). Aplica un filtro **jq 1.8.1** a una entrada estructurada y escribe el resultado en la salida estándar.

A diferencia de `jq`, `tq` puede leer **JSON, TOML, YAML y CSV**. El lenguaje de filtros, las opciones y los códigos de salida siguen jq 1.8.1. El motor es la biblioteca real `libjq`, de modo que los módulos, `inputs`, `halt_error`, `--stream` y otras funciones de jq se comportan como en `jq`.

## Contenido

1. [Instalación](installation.md)
2. [Uso](usage.md)
3. [Referencia de la línea de comandos](cli.md)
4. [Desarrollo, pruebas y publicaciones](development.md)

## Qué hace tq

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- La entrada predeterminada es JSON, igual que en `jq`.
- Los archivos que terminan en `.toml`, `.yaml`, `.yml` o `.csv` se detectan automáticamente.
- La salida predeterminada es JSON. La salida YAML, TOML y CSV está disponible mediante opciones.
- La entrada JSON acepta comentarios JSONC (`//` y `/* */`). La salida JSONC/TOML/YAML del mismo formato conserva los comentarios. `-i` edita los archivos in situ.
- El lenguaje de filtros es jq. Consulte el [manual de jq](https://jqlang.org/manual/) para el lenguaje en sí.

## Ejemplos rápidos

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

## Datos del proyecto

| Elemento | Valor |
|------|--------|
| Lenguaje | Go 1.27+ with CGO |
| Motor jq | libjq 1.8.1 |
| Formatos de entrada | JSON, TOML, YAML, CSV |
| Formatos de salida | JSON (predeterminado), TOML, YAML, CSV |
| Licencia | MIT |
| Repositorio | https://github.com/raidkon-world/tq |

## Otros idiomas

Consulte el [índice de documentación](../README.md) para todas las traducciones.
