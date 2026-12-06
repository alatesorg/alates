#!/usr/bin/env bash
set -euo pipefail

REPO_URL="${ALATES_REPO:-https://github.com/triandi30/alates.git}"
INSTALL_DIR="${ALATES_DIR:-alates}"

echo "==> Alates CMS Installer (https://alates.org)"

if ! command -v git >/dev/null 2>&1; then
  echo "Error: git is required. Please install git first." >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go 1.22+ is required. Install from https://go.dev/dl/" >&2
  exit 1
fi

if [ -d "$INSTALL_DIR/.git" ]; then
  echo "==> Updating existing repository in $INSTALL_DIR..."
  git -C "$INSTALL_DIR" pull --ff-only
else
  echo "==> Cloning $REPO_URL into $INSTALL_DIR..."
  git clone --depth 1 "$REPO_URL" "$INSTALL_DIR"
fi

cd "$INSTALL_DIR"
echo "==> Building single Go binary (CGO_ENABLED=0)..."
mkdir -p bin data
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/alates ./cmd/alates

echo ""
echo "==> Build complete!"
echo "    Run:  cd $INSTALL_DIR && ./bin/alates"
echo "    Open: http://localhost:8080/install"
