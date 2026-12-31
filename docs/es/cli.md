# Referencia de la línea de comandos

`tq --help` imprime la lista completa de opciones. Las opciones coinciden con jq 1.8.1, más las de formato.

## Opciones compatibles con jq

| Opción | Descripción |
|--------|-------------|
| `-n`, `--null-input` | Usar `null` como único valor de entrada. |
| `-R`, `--raw-input` | Leer cada línea de entrada como una cadena. |
| `-s`, `--slurp` | Leer todas las entradas en un solo arreglo. |
| `-c`, `--compact-output` | JSON compacto en lugar de JSON con formato. |
| `-r`, `--raw-output` | Escribir cadenas sin comillas. |
| `--raw-output0` | Como `-r`, y terminar cada valor con NUL. |
| `-j`, `--join-output` | Como `-r`, sin salto de línea tras cada valor. |
| `-a`, `--ascii-output` | Escapar caracteres no ASCII. |
| `-S`, `--sort-keys` | Ordenar las claves de los objetos en la salida. |
| `-C`, `--color-output` | Colorear JSON aunque no sea un terminal. |
| `-M`, `--monochrome-output` | Desactivar el color. |
| `--tab` | Sangrar con tabulaciones. |
| `--indent n` | Sangrar con `n` espacios (`-1` significa tabulaciones, máximo `7`). |
| `--unbuffered` | Vaciar el búfer tras cada valor de salida. |
| `--stream` | Analizar la entrada en modo de flujo. |
| `--stream-errors` | Como `--stream`, e informar errores de análisis como arreglos. |
| `--seq` | Usar `application/json-seq` (JSON separado por RS). |
| `-f`, `--from-file` | Leer el filtro desde un archivo. |
| `-L`, `--library-path dir` | Buscar módulos en el directorio `dir`. |
| `--arg name value` | Vincular `$name` a una cadena. |
| `--argjson name value` | Vincular `$name` a un valor JSON. |
| `--slurpfile name file` | Vincular `$name` a un arreglo de valores JSON de `file`. |
| `--rawfile name file` | Vincular `$name` al contenido bruto de `file`. |
| `--args` | Los argumentos restantes se convierten en cadenas de `$ARGS.positional`. |
| `--jsonargs` | Los argumentos restantes se convierten en valores JSON de `$ARGS.positional`. |
| `-e`, `--exit-status` | Establecer el código de salida a partir del último valor de salida. |
| `-b`, `--binary` | Aceptado por compatibilidad con jq. |
| `-V`, `--version` | Imprimir la versión. |
| `--build-configuration` | Imprimir información de compilación. |
| `-h`, `--help` | Imprimir la ayuda. |
| `--` | Dejar de analizar opciones. |
| `--run-tests [file]` | Ejecutar el formato de la suite de pruebas de jq. |

Los argumentos con nombre también están disponibles como `$ARGS.named`. Los posicionales son `$ARGS.positional`.

## Opciones de formato de tq

| Opción | Descripción |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv` o `auto` (predeterminado). |
| `--output-format f` | `json` (predeterminado), `toml`, `yaml` o `csv`. |
| `--toml-input` | Igual que `--input-format toml`. |
| `--yaml-input` | Igual que `--input-format yaml`. |
| `--csv-input` | Igual que `--input-format csv`. |
| `--toml-output` | Igual que `--output-format toml`. |
| `--yaml-output` | Igual que `--output-format yaml`. |
| `--csv-output` | Igual que `--output-format csv`. |
| `--csv-no-header` | Tratar el CSV como arreglos en lugar de objetos. |
| `-i`, `--in-place` | Reescribe los archivos de entrada. La salida JSONC/TOML/YAML del mismo formato conserva los comentarios. |

## Entorno

| Variable | Significado |
|----------|---------|
| `JQ_COLORS` | Esquema de color usado por libjq, mismo formato que jq. |
| `NO_COLOR` | Si está definida y no vacía, desactiva el color salvo que se indique `-C`. |

## Versión

```bash
tq --version
# tq-0.0.2 (jq-1.8.1)
```
