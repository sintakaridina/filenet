#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
CONFIG_DIR="${CONFIG_DIR:-$HOME/.config/filenet}"
SERVICE_DIR="$HOME/.config/systemd/user"
DESKTOP_DIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons/hicolor/256x256/apps"
DESKTOP_SHORTCUT="${DESKTOP_SHORTCUT:-0}"
NO_AUTOSTART="${NO_AUTOSTART:-0}"

mkdir -p "$INSTALL_DIR" "$CONFIG_DIR" "$SERVICE_DIR" "$DESKTOP_DIR" "$ICON_DIR" "$ROOT/dist" "$ROOT/assets"

if [[ ! -f "$CONFIG_DIR/config.yaml" ]]; then
  cp "$ROOT/configs/config.example.yaml" "$CONFIG_DIR/config.yaml"
  echo "Created $CONFIG_DIR/config.yaml - edit peer_host and shared_secret before starting."
fi

pushd "$ROOT" >/dev/null
go run ./scripts/export-icons.go
CGO_ENABLED=1 go build -o dist/filenet ./cmd/network-drive
popd >/dev/null

cp "$ROOT/dist/filenet" "$INSTALL_DIR/filenet"
chmod +x "$INSTALL_DIR/filenet"
cp "$ROOT/assets/filenet.png" "$ICON_DIR/filenet.png"

cat > "$DESKTOP_DIR/filenet.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=FileNet
GenericName=File Transfer
Comment=Cross-device file transfer between Linux and Windows
Exec=$INSTALL_DIR/filenet -config $CONFIG_DIR/config.yaml
Icon=filenet
Terminal=false
Categories=Network;Utility;
StartupNotify=false
Keywords=file;transfer;synergy;clipboard;
EOF

chmod +x "$DESKTOP_DIR/filenet.desktop"
update-desktop-database "$HOME/.local/share/applications" 2>/dev/null || true

if [[ "$DESKTOP_SHORTCUT" == "1" ]]; then
  cp "$DESKTOP_DIR/filenet.desktop" "$HOME/Desktop/filenet.desktop"
  chmod +x "$HOME/Desktop/filenet.desktop"
  echo "Desktop shortcut: $HOME/Desktop/filenet.desktop"
fi

if [[ "$NO_AUTOSTART" != "1" ]]; then
  cat > "$SERVICE_DIR/filenet.service" <<EOF
[Unit]
Description=FileNet cross-device file agent
After=graphical-session.target

[Service]
Type=simple
ExecStart=$INSTALL_DIR/filenet -config $CONFIG_DIR/config.yaml
Restart=on-failure
Environment=DISPLAY=:0

[Install]
WantedBy=default.target
EOF

  systemctl --user daemon-reload
  systemctl --user enable --now filenet.service
  echo "Auto-start enabled (systemd user service: filenet)."
else
  echo "Skipped auto-start. Launch FileNet from the app menu."
fi

echo ""
echo "FileNet installed. Find it in your application menu as 'FileNet'."
echo "Config: $CONFIG_DIR/config.yaml"
