# FileNet

Cross-device file copy for **Linux** and **Windows** over LAN. Complements [Synergy](https://symless.com/synergy) (shared keyboard/mouse) with explicit file transfer hotkeys.

```
Ctrl+C  files in file manager
Ctrl+Shift+C  send to peer
Ctrl+Shift+V  paste into active folder on peer
```

## Requirements

| | |
|---|---|
| Network | Same LAN; static IP or DHCP reservation recommended |
| Windows | 10/11 |
| Linux | X11 + CGO (`CGO_ENABLED=1`); `xclip` recommended; `xdotool` optional (X11 only) |
| Firewall | Allow inbound TCP on `listen_port` (default `9876`) |

## Quick start

### 1. Build

**Windows (PowerShell):**

```powershell
go mod tidy
go run ./scripts/export-icons.go
go build -o dist/filenet.exe ./cmd/network-drive
```

**Linux:**

```bash
go mod tidy
go run ./scripts/export-icons.go
CGO_ENABLED=1 go build -o dist/filenet ./cmd/network-drive
```

### 2. Configure

```bash
cp configs/config.example.yaml config.yaml
```

Edit `config.yaml` on **both** PCs:

| Field | Description |
|-------|-------------|
| `peer_host` | IP of the **other** PC |
| `shared_secret` | Same value on both sides (any strong string) |
| `listen_port` | TCP port (default `9876`) |

Example — Linux `192.168.0.10`, Windows `192.168.0.20`:

```yaml
# Linux
peer_host: "192.168.0.20"
shared_secret: "your-secret-here"

# Windows
peer_host: "192.168.0.10"
shared_secret: "your-secret-here"
```

### 3. Run (development)

```powershell
.\dist\filenet.exe -config config.yaml
```

```bash
./dist/filenet -config config.yaml
```

## Install (recommended)

Install copies the binary and creates shortcuts. **Config lives outside the repo.**

| OS | Config path after install |
|----|---------------------------|
| Windows | `%LOCALAPPDATA%\FileNet\config.yaml` |
| Linux | `~/.config/filenet/config.yaml` |

**Windows:**

```powershell
powershell -ExecutionPolicy Bypass -File scripts\install-windows.ps1 -DesktopShortcut
notepad "$env:LOCALAPPDATA\FileNet\config.yaml"
```

**Linux:**

```bash
DESKTOP_SHORTCUT=1 bash scripts/install-linux.sh
nano ~/.config/filenet/config.yaml
```

Pin **FileNet** from Start Menu (Windows) or app launcher (Linux).

## Uninstall

**Windows:**

```powershell
powershell -ExecutionPolicy Bypass -File scripts\uninstall-windows.ps1
# keep config: add -KeepConfig
```

**Linux:**

```bash
bash scripts/uninstall-linux.sh
# keep config: KEEP_CONFIG=1 bash scripts/uninstall-linux.sh
```

## Project structure

```
cmd/network-drive/     Entry point (tray on Windows)
internal/
  app/                 Hotkey orchestration
  clipboard/           Platform clipboard readers
  config/              YAML configuration
  explorer/            Active folder detection
  transfer/            TCP protocol + staging
  icon/                Tray icon (vector + embed)
configs/
  config.example.yaml  Template (safe to commit)
scripts/
  install-*.sh/ps1       Install shortcuts + autostart
  uninstall-*.sh/ps1     Remove installed app
  export-icons.go        Regenerate icon assets
docs/
  E2E_CHECKLIST.md     Manual test checklist
  PUBLISHING.md        What not to push to GitHub
```

## Security

- `shared_secret` is a simple LAN passphrase, not encryption. Use only on trusted networks.
- **Never commit** `config.yaml`, `.env`, or installed config from `%LOCALAPPDATA%` / `~/.config/filenet/`.
- See [docs/PUBLISHING.md](docs/PUBLISHING.md) before pushing to GitHub.

## Troubleshooting

| Issue | Fix |
|-------|-----|
| `authentication rejected` | `shared_secret` must match on both PCs; check installed config path |
| `clipboard does not contain files` | `Ctrl+C` files in file manager first |
| `No received files in staging` | Send from other PC with `Ctrl+Shift+C` first |
| Paste went to Downloads | Focus Nautilus/Explorer on target folder before `Ctrl+Shift+V` |
| Hotkey not working (Linux) | Build with `CGO_ENABLED=1`; X11 session required |
| Connection refused | Check peer IP, firewall, both agents running |

## Development

```bash
go test ./...
go run ./scripts/export-icons.go   # after icon changes
```

Manual E2E: [docs/E2E_CHECKLIST.md](docs/E2E_CHECKLIST.md).

## License

MIT — see [LICENSE](LICENSE).
