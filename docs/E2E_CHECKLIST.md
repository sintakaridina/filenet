# E2E Manual Test Checklist

Use this checklist on your Linux + Windows LAN (with Synergy running).

## Setup

- [ ] Both PCs on same subnet
- [ ] `config.yaml` on each PC with correct `peer_host` and matching `shared_secret`
- [ ] Firewall allows TCP `9876` (or your `listen_port`) inbound on both PCs
- [ ] Agent running on both PCs (tray icon visible)

## Basic transfer (Linux → Windows)

- [ ] Linux: select 3 files in Nautilus, `Ctrl+C`
- [ ] Linux: `Ctrl+Shift+C` — notification "Sending 3 file(s)..."
- [ ] Windows: notification "Received 3 file(s)"
- [ ] Windows: open target folder in Explorer
- [ ] Windows: `Ctrl+Shift+V` — files appear in that folder

## Reverse (Windows → Linux)

- [ ] Windows: copy files, `Ctrl+Shift+C`
- [ ] Linux: open folder in Nautilus, `Ctrl+Shift+V`

## Edge cases

- [ ] File > 100 MB transfers with correct size
- [ ] Existing filename gets ` (1)` suffix
- [ ] `Ctrl+Shift+C` with empty clipboard shows error toast
- [ ] `Ctrl+Shift+V` with no staging shows error toast
- [ ] Wrong secret on one PC — send fails / auth rejected

## Notes

Record peer IPs, errors, and desktop environment (GNOME/KDE) for Linux folder detection issues.
