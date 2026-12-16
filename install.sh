#!/bin/sh
set -eu

REPO="gryuser/agy-unlock-mini"
INSTALL_DIR="${AGY_UNLOCK_INSTALL_DIR:-$HOME/.local/bin}"
BIN_PATH="$INSTALL_DIR/agy-unlock"
mkdir -p "$INSTALL_DIR"

OS="$(uname -s)"
ARCH="$(uname -m)"

installed_bin=0
if [ "$OS" = "Linux" ] && { [ "$ARCH" = "x86_64" ] || [ "$ARCH" = "amd64" ]; }; then
  URL="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" \
    | grep -o 'https://[^"]*linux-x64"' | tr -d '"' | head -n 1 || true)"
  if [ -n "$URL" ]; then
    echo "Downloading $URL ..."
    if curl -fL "$URL" -o "$BIN_PATH.tmp"; then
      chmod +x "$BIN_PATH.tmp"
      if "$BIN_PATH.tmp" --help >/dev/null 2>&1; then
        mv -f "$BIN_PATH.tmp" "$BIN_PATH"
        installed_bin=1
      else
        echo "Prebuilt binary is incompatible with this system glibc; falling back to agy_unlock.py..."
        rm -f "$BIN_PATH.tmp"
      fi
    else
      rm -f "$BIN_PATH.tmp"
    fi
  fi
fi

if [ "$installed_bin" -eq 0 ]; then
  echo "Downloading agy_unlock.py ..."
  curl -fsSL "https://raw.githubusercontent.com/$REPO/main/agy_unlock.py" -o "$BIN_PATH.tmp"
  mv -f "$BIN_PATH.tmp" "$BIN_PATH"
  chmod +x "$BIN_PATH"
fi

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
  echo "Open TUI:   $BIN_PATH"
  echo "Quick patch: $BIN_PATH patch"
fi
