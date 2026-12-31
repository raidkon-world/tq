#!/bin/sh
set -eu

REPO="raidkon-world/tq"
VERSION="${TQ_VERSION:-latest}"
INSTALL_DIR="${TQ_INSTALL_DIR:-}"

need() {
  command -v "$1" >/dev/null 2>&1
}

download() {
  url="$1"
  dest="$2"
  if need curl; then
    curl -fsSL "$url" -o "$dest"
  elif need wget; then
    wget -qO "$dest" "$url"
  else
    echo "tq install: need curl or wget" >&2
    exit 1
  fi
}

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$os" in
  linux) os="linux" ;;
  darwin) os="darwin" ;;
  *)
    echo "tq install: unsupported OS: $os" >&2
    exit 1
    ;;
esac

case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *)
    echo "tq install: unsupported architecture: $arch" >&2
    exit 1
    ;;
esac

asset="tq.${os}.${arch}"

if [ "$VERSION" = "latest" ]; then
  url="https://github.com/${REPO}/releases/latest/download/${asset}"
else
  case "$VERSION" in
    v*) tag="$VERSION" ;;
    *) tag="v${VERSION}" ;;
  esac
  url="https://github.com/${REPO}/releases/download/${tag}/${asset}"
fi

if [ -z "$INSTALL_DIR" ]; then
  if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
    INSTALL_DIR="/usr/local/bin"
  else
    INSTALL_DIR="${HOME}/.local/bin"
  fi
fi

mkdir -p "$INSTALL_DIR"
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT

echo "Downloading ${url}"
download "$url" "$tmp"
chmod +x "$tmp"
mv "$tmp" "${INSTALL_DIR}/tq"
trap - EXIT

echo "Installed ${INSTALL_DIR}/tq"
case ":$PATH:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo "Add ${INSTALL_DIR} to PATH to run tq from any directory."
    ;;
esac
