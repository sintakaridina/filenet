//go:build linux

package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/network-drive/network-drive/internal/app"
	"github.com/network-drive/network-drive/internal/brand"
	"github.com/network-drive/network-drive/internal/notify"
)

func runUI(application *app.App, onQuit func()) {
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		onQuit()
	}()

	log.Printf("%s agent running. %s", brand.Name, brand.Tooltip)
	if err := application.Run(); err != nil {
		notify.Alert(brand.Name, fmt.Sprintf("Agent stopped: %v", err))
		log.Fatalf("agent: %v", err)
	}
}
