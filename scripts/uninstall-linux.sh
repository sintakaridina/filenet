#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
CONFIG_DIR="${CONFIG_DIR:-$HOME/.config/filenet}"
SERVICE_DIR="$HOME/.config/systemd/user"
DESKTOP_DIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons/hicolor/256x256/apps"
KEEP_CONFIG="${KEEP_CONFIG:-0}"

echo "Stopping FileNet..."
systemctl --user stop filenet.service 2>/dev/null || true
systemctl --user disable filenet.service 2>/dev/null || true
pkill -f '/filenet -config' 2>/dev/null || true

rm -f "$SERVICE_DIR/filenet.service"
rm -f "$INSTALL_DIR/filenet"
rm -f "$DESKTOP_DIR/filenet.desktop"
rm -f "$HOME/Desktop/filenet.desktop"
rm -f "$ICON_DIR/filenet.png"

systemctl --user daemon-reload 2>/dev/null || true
update-desktop-database "$HOME/.local/share/applications" 2>/dev/null || true

if [[ "$KEEP_CONFIG" == "1" ]]; then
  echo "Kept config: $CONFIG_DIR"
else
  rm -rf "$CONFIG_DIR"
  echo "Removed config: $CONFIG_DIR"
fi

echo "FileNet uninstalled."
