#!/usr/bin/env sh
# Installs the wfr CLI (github.com/D-Andreev/ai-workflow-routines) from the
# latest GitHub Release. Linux/macOS only. Override the install dir with
# WFR_INSTALL_DIR (defaults to $HOME/.local/bin, which must be on PATH).
set -eu

REPO="D-Andreev/ai-workflow-routines"
INSTALL_DIR="${WFR_INSTALL_DIR:-$HOME/.local/bin}"

os=$(uname -s)
arch=$(uname -m)

case "$os" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  *)
    echo "wfr install: unsupported OS: $os (this script supports linux/darwin only)" >&2
    exit 1
    ;;
esac

case "$arch" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *)
    echo "wfr install: unsupported architecture: $arch" >&2
    exit 1
    ;;
esac

asset="wfr_${os}_${arch}.tar.gz"
url="https://github.com/${REPO}/releases/latest/download/${asset}"

tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT

echo "wfr install: downloading ${url}" >&2
curl -fsSL "$url" -o "${tmp_dir}/${asset}"
tar -xzf "${tmp_dir}/${asset}" -C "$tmp_dir" wfr

mkdir -p "$INSTALL_DIR"
mv "${tmp_dir}/wfr" "${INSTALL_DIR}/wfr"
chmod +x "${INSTALL_DIR}/wfr"

echo "wfr install: installed to ${INSTALL_DIR}/wfr" >&2
case ":$PATH:" in
  *":${INSTALL_DIR}:"*) ;;
  *) echo "wfr install: add ${INSTALL_DIR} to PATH, e.g. export PATH=\"${INSTALL_DIR}:\$PATH\"" >&2 ;;
esac
