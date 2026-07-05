package main

import (
	"flag"
	"log"
	"os"

	"github.com/network-drive/network-drive/internal/app"
	"github.com/network-drive/network-drive/internal/config"
	"github.com/network-drive/network-drive/internal/instance"
	"github.com/network-drive/network-drive/internal/notify"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	release, err := instance.Acquire()
	if err != nil {
		notify.Info("", "FileNet is already running in the system tray.")
		os.Exit(0)
	}
	defer release()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("app: %v", err)
	}

	runUI(application, func() {
		application.Close()
		os.Exit(0)
	})
}
