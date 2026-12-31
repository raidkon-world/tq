# Desarrollo, pruebas y publicaciones

## Estructura del repositorio

```text
cmd/tq/                 Punto de entrada de la CLI
internal/cli/           Análisis de opciones y ejecución
internal/format/        Conversión de JSON, TOML, YAML y CSV
internal/libjq/         Puente CGO hacia libjq
third_party/            Fuentes de jq 1.8.1 incluidas
docs/<lang>/            Documentación por idioma
install.sh              Instalador Unix
install.bat             Instalador Windows
```

## Compilación

```bash
make          # compilar libjq y bin/tq
make test     # pruebas unitarias
make cover    # pruebas; falla si la cobertura es inferior al 100%
make clean
```

`internal/libjq` envuelve `libjq` porque `tq` ejecuta los filtros con el motor real de jq. Eso es lo que mantiene el lenguaje compatible con jq 1.8.1.

## Pruebas

El proyecto exige una cobertura de sentencias del **100%** en los paquetes Go:

```bash
make cover
```

CI ejecuta el mismo objetivo en cada push y pull request hacia `master`.

## Publicaciones

El flujo **Release** se ejecuta en cada push a `master`:

1. Lee la versión desde `internal/cli/help.go`.
2. Omite el resto si ya existe un GitHub Release para esa versión.
3. Ejecuta las pruebas.
4. Compila binarios de publicación para Linux, macOS y Windows en amd64 y arm64. Los binarios de Linux se compilan en un contenedor Docker Alpine y se enlazan estáticamente con musl, así que no requieren glibc.
5. Publica un GitHub Release con:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## Licencia

`tq` se publica bajo la **licencia MIT**. Véase [LICENSE](../../LICENSE).

`tq` incluye jq 1.8.1, que también tiene licencia MIT. Véase [NOTICE](../../NOTICE).
