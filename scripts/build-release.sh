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
extralibs=""
ldflags="-s -w"
if [[ "$GOOS" == "windows" ]]; then
  extralibs="-lshlwapi -pthread"
fi
if [[ "$GOOS" == "linux" ]]; then
  if ! (ldd --version 2>&1 || true) | grep -qi musl; then
    echo "Linux release builds must use musl so the binary does not depend on glibc" >&2
    exit 1
  fi
  extralibs="-lpthread"
  ldflags="-s -w -linkmode external -extldflags -static"
fi
export CGO_LDFLAGS="${cgo_prefix}/lib/libjq.a ${cgo_prefix}/lib/libonig.a -lm ${extralibs}"

make -C "$ROOT" libjq PREFIX="$PREFIX"

mkdir -p "$OUT_DIR"
go build -trimpath -ldflags="${ldflags}" -o "${OUT_DIR}/${artifact}" ./cmd/tq
echo "built ${OUT_DIR}/${artifact}"
