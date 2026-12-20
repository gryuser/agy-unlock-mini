#!/bin/sh
set -eu

REPO="gryuser/antigravity-unlock-app"
INSTALL_DIR="${AGY_UNLOCK_INSTALL_DIR:-$HOME/.local/bin}"
BIN_PATH="$INSTALL_DIR/agy-unlock"

OS="$(uname -s)"
ARCH="$(uname -m)"

if [ "$OS" != "Linux" ] || { [ "$ARCH" != "x86_64" ] && [ "$ARCH" != "amd64" ]; }; then
  echo "Error: unsupported OS/architecture ($OS/$ARCH)." >&2
  echo "This installer downloads the static Linux x64 binary (CGO_ENABLED=0)." >&2
  echo "For macOS (.dmg/.zip), Windows (.exe), or other builds, download from:" >&2
  echo "  https://github.com/$REPO/releases/latest" >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR"

URL="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" \
  | grep -o 'https://[^"]*linux-x64"' | tr -d '"' | head -n 1 || true)"

if [ -z "$URL" ]; then
  echo "Error: could not find a linux-x64 binary in the latest release of $REPO." >&2
  echo "Check https://github.com/$REPO/releases/latest" >&2
  exit 1
fi

echo "Downloading $URL ..."
if ! curl -fL "$URL" -o "$BIN_PATH.tmp"; then
  rm -f "$BIN_PATH.tmp"
  echo "Error: failed to download $URL" >&2
  exit 1
fi

chmod +x "$BIN_PATH.tmp"
if ! "$BIN_PATH.tmp" --help >/dev/null 2>&1; then
  rm -f "$BIN_PATH.tmp"
  echo "Error: downloaded binary failed self-check (--help)." >&2
  exit 1
fi

mv -f "$BIN_PATH.tmp" "$BIN_PATH"

echo "Installed: $BIN_PATH"
case ":${PATH:-}:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "Tip: add $INSTALL_DIR to PATH (export PATH=\"$INSTALL_DIR:\$PATH\")" ;;
esac

if [ "$#" -gt 0 ]; then
  exec "$BIN_PATH" "$@"
else
  "$BIN_PATH" status
  echo ""
  echo "Open TUI:    $BIN_PATH"
  echo "Quick patch: $BIN_PATH patch"
fi
