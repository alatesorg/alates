#!/usr/bin/env bash
set -euo pipefail

REPO_SLUG="${ALATES_REPO_SLUG:-alatesorg/alates}"
INSTALL_DIR="${ALATES_DIR:-alates}"

echo "==> Alates CMS Installer (https://alates.org)"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH_RAW="$(uname -m)"
case "$ARCH_RAW" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *) ARCH="$ARCH_RAW" ;;
esac

mkdir -p "$INSTALL_DIR/bin" "$INSTALL_DIR/data"
BIN_PATH="$INSTALL_DIR/bin/alates"
RELEASE_URL="https://github.com/$REPO_SLUG/releases/latest/download/alates-${OS}-${ARCH}"

if command -v curl >/dev/null 2>&1 && curl -fsSLI "$RELEASE_URL" >/dev/null 2>&1; then
  echo "==> Downloading pre-built binary for ${OS}/${ARCH}..."
  curl -fsSL "$RELEASE_URL" -o "$BIN_PATH"
  chmod +x "$BIN_PATH"
  echo ""
  echo "==> Installed pre-built binary to $BIN_PATH"
  echo "    Run:  cd $INSTALL_DIR && ./bin/alates"
  echo "    Open: http://localhost:8080/install"
  exit 0
fi

echo "==> Pre-built binary not matched for ${OS}/${ARCH}; building from source..."
if ! command -v git >/dev/null 2>&1; then
  echo "Error: git is required when building from source." >&2
  exit 1
fi
if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go 1.22+ is required when building from source (https://go.dev/dl/)." >&2
  exit 1
fi

if [ -d "$INSTALL_DIR/.git" ]; then
  git -C "$INSTALL_DIR" pull --ff-only
else
  git clone --depth 1 "https://github.com/${REPO_SLUG}.git" "$INSTALL_DIR"
fi

cd "$INSTALL_DIR"
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/alates ./cmd/alates
echo ""
echo "==> Build complete!"
echo "    Run:  cd $INSTALL_DIR && ./bin/alates"
echo "    Open: http://localhost:8080/install"
