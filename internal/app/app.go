package app

import (
	"fmt"
	"log"
	"sync"

	"github.com/network-drive/network-drive/internal/brand"
	"github.com/network-drive/network-drive/internal/clipboard"
	"github.com/network-drive/network-drive/internal/config"
	"github.com/network-drive/network-drive/internal/explorer"
	"github.com/network-drive/network-drive/internal/hotkey"
	"github.com/network-drive/network-drive/internal/notify"
	"github.com/network-drive/network-drive/internal/transfer"
)

type App struct {
	cfg     config.Config
	staging *transfer.Staging
	server  *transfer.Server
	hotkeys *hotkey.Manager
	clip    clipboard.Reader
	mu      sync.Mutex
	status  string
}

func New(cfg config.Config) (*App, error) {
	stagingDir, err := cfg.ResolveStagingDir()
	if err != nil {
		return nil, err
	}
	staging, err := transfer.NewStaging(stagingDir)
	if err != nil {
		return nil, err
	}

	server := transfer.NewServer(cfg.SharedSecret, staging)
	server.OnReceived(func(t *transfer.StagingTransfer) {
		notify.Info(brand.Name, fmt.Sprintf("Received %d file(s). Press Ctrl+Shift+V to paste.", len(t.Files)))
	})

	a := &App{
		cfg:     cfg,
		staging: staging,
		server:  server,
		clip:    clipboard.New(),
		status:  "starting",
	}
	return a, nil
}

func (a *App) Run() error {
	addr := transfer.ListenAddress(a.cfg.ListenPort)
	if err := a.server.Listen(addr); err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	log.Printf("listening on %s, peer %s", a.server.Address(), a.cfg.PeerAddress())

	hk, err := hotkey.New(a.cfg.Hotkeys.Send, a.cfg.Hotkeys.Paste)
	if err != nil {
		return err
	}
	a.hotkeys = hk
	a.status = "ready"
	notify.Info(brand.Name, "Ready — Ctrl+Shift+C send · Ctrl+Shift+V paste")

	for {
		select {
		case <-hk.Send():
			go a.handleSend()
		case <-hk.Paste():
			go a.handlePaste()
		}
	}
}

func (a *App) handleSend() {
	a.mu.Lock()
	defer a.mu.Unlock()

	paths, err := a.clip.FilePaths()
	if err != nil {
		notify.Alert(brand.Name, err.Error())
		return
	}

	notify.Info(brand.Name, fmt.Sprintf("Sending %d file(s)...", len(paths)))
	result, err := transfer.Send(a.cfg.PeerAddress(), a.cfg.SharedSecret, transfer.ItemsFromPaths(paths))
	if err != nil {
		notify.Alert(brand.Name, fmt.Sprintf("Send failed: %v", err))
		return
	}
	notify.Info(brand.Name, fmt.Sprintf("Sent successfully (%s)", result.ID))
}

func (a *App) handlePaste() {
	a.mu.Lock()
	defer a.mu.Unlock()

	current := a.staging.Current()
	if current == nil || len(current.Files) == 0 {
		notify.Alert(brand.Name, "No received files in staging. Send from the other PC first.")
		return
	}

	dest, detected := explorer.ActiveFolder()
	if !detected {
		notify.Info(brand.Name, fmt.Sprintf("Could not detect active folder; using %s", dest))
	}

	pasted, err := current.PasteTo(dest)
	if err != nil {
		notify.Alert(brand.Name, fmt.Sprintf("Paste failed: %v", err))
		return
	}
	notify.Info(brand.Name, fmt.Sprintf("Pasted %d file(s) to %s", len(pasted), dest))
}

func (a *App) SendFromPaths(paths []string) error {
	_, err := transfer.Send(a.cfg.PeerAddress(), a.cfg.SharedSecret, transfer.ItemsFromPaths(paths))
	return err
}

func (a *App) PasteToFolder(folder string) ([]string, error) {
	current := a.staging.Current()
	if current == nil {
		return nil, fmt.Errorf("no staging transfer available")
	}
	return current.PasteTo(folder)
}

func (a *App) Close() {
	if a.hotkeys != nil {
		a.hotkeys.Close()
	}
	_ = a.server.Close()
}
