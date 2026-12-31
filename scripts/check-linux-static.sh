#!/usr/bin/env bash
set -euo pipefail

bin="${1:?usage: check-linux-static.sh <binary>}"

if [[ ! -f "$bin" ]]; then
  echo "missing binary: $bin" >&2
  exit 1
fi

file "$bin"

if readelf -l "$bin" | grep -q 'INTERP'; then
  echo "$bin is dynamically linked: ELF interpreter present" >&2
  exit 1
fi

if readelf -d "$bin" 2>/dev/null | grep -q 'NEEDED'; then
  echo "$bin is dynamically linked: DT_NEEDED entries present" >&2
  exit 1
fi

if readelf -s "$bin" | grep -q 'GLIBC_'; then
  echo "$bin requires glibc symbols" >&2
  exit 1
fi

echo "$bin is a static Linux binary with no glibc dependency"
