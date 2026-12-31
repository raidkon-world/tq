#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

GOOS="${GOOS:-$(go env GOOS)}"
GOARCH="${GOARCH:-$(go env GOARCH)}"
PREFIX="${PREFIX:-$ROOT/.deps/install-${GOOS}-${GOARCH}}"
OUT_DIR="${OUT_DIR:-$ROOT/dist}"

ext=""
if [[ "$GOOS" == "windows" ]]; then
  ext=".exe"
fi

artifact="tq.${GOOS}.${GOARCH}${ext}"

export CGO_ENABLED=1
export GOOS GOARCH

cgo_prefix="$PREFIX"
if [[ "$GOOS" == "windows" ]] && command -v cygpath >/dev/null 2>&1; then
  cgo_prefix="$(cygpath -w "$PREFIX")"
fi
export CGO_CFLAGS="-I${cgo_prefix}/include"
winlibs=""
if [[ "$GOOS" == "windows" ]]; then
  winlibs="-lshlwapi -pthread"
fi
export CGO_LDFLAGS="${cgo_prefix}/lib/libjq.a ${cgo_prefix}/lib/libonig.a -lm ${winlibs}"

make -C "$ROOT" libjq PREFIX="$PREFIX"

mkdir -p "$OUT_DIR"
go build -trimpath -ldflags="-s -w" -o "${OUT_DIR}/${artifact}" ./cmd/tq
echo "built ${OUT_DIR}/${artifact}"
