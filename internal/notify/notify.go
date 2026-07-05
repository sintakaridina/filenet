package notify

import (
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/gen2brain/beeep"
	"github.com/network-drive/network-drive/internal/brand"
	"github.com/network-drive/network-drive/internal/icon"
)

func init() {
	beeep.AppName = brand.Name
}

var (
	iconOnce sync.Once
	iconPath string
)

func iconFile() string {
	iconOnce.Do(func() {
		path := filepath.Join(os.TempDir(), "filenet-tray.png")
		if err := os.WriteFile(path, icon.PNG(), 0o644); err == nil {
			iconPath = path
		}
	})
	return iconPath
}

func Info(title, message string) {
	if title == "" {
		title = brand.Name
	}
	log.Printf("%s: %s", title, message)
	if err := beeep.Notify(title, message, iconFile()); err != nil {
		log.Printf("notify failed: %v", err)
	}
}

func Alert(title, message string) {
	if title == "" {
		title = brand.Name
	}
	log.Printf("ALERT %s: %s", title, message)
	if err := beeep.Alert(title, message, iconFile()); err != nil {
		log.Printf("alert failed: %v", err)
	}
}
