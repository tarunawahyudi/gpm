#!/bin/sh
# Installs the latest gpm release for the current OS/arch.
#
#   curl -fsSL https://github.com/tarunawahyudi/gpm/releases/latest/download/install.sh | sh
#
# Override the install directory with GPM_INSTALL_DIR (default: /usr/local/bin,
# or ~/.local/bin if that isn't writable).
set -eu

REPO="tarunawahyudi/gpm"

os() {
  case "$(uname -s)" in
    Darwin) echo darwin ;;
    Linux) echo linux ;;
    *) echo "unsupported OS: $(uname -s)" >&2; exit 1 ;;
  esac
}

arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo amd64 ;;
    arm64|aarch64) echo arm64 ;;
    *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
  esac
}

OS=$(os)
ARCH=$(arch)

echo "Detecting latest gpm release..."
LATEST_URL="https://api.github.com/repos/${REPO}/releases/latest"
VERSION=$(curl -fsSL "$LATEST_URL" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
if [ -z "$VERSION" ]; then
  echo "Could not determine the latest gpm version. Download manually from:" >&2
  echo "  https://github.com/${REPO}/releases" >&2
  exit 1
fi
VERSION_NUM=${VERSION#v}

ASSET="gpm_${VERSION_NUM}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET}"

TMPDIR=$(mktemp -d)
trap 'rm -rf "$TMPDIR"' EXIT

echo "Downloading ${URL}..."
curl -fsSL "$URL" -o "${TMPDIR}/${ASSET}"
tar -xzf "${TMPDIR}/${ASSET}" -C "$TMPDIR" gpm

INSTALL_DIR="${GPM_INSTALL_DIR:-/usr/local/bin}"
if [ ! -w "$INSTALL_DIR" ] 2>/dev/null; then
  INSTALL_DIR="${HOME}/.local/bin"
  mkdir -p "$INSTALL_DIR"
fi

install -m 0755 "${TMPDIR}/gpm" "${INSTALL_DIR}/gpm"
echo "Installed gpm ${VERSION} to ${INSTALL_DIR}/gpm"

case ":$PATH:" in
  *":${INSTALL_DIR}:"*) ;;
  *) echo "Note: ${INSTALL_DIR} is not on your PATH. Add it to your shell profile." ;;
esac

"${INSTALL_DIR}/gpm" version
