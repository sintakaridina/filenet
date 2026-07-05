//go:build windows

package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/getlantern/systray"
	"github.com/network-drive/network-drive/internal/app"
	"github.com/network-drive/network-drive/internal/brand"
	"github.com/network-drive/network-drive/internal/icon"
	"github.com/network-drive/network-drive/internal/notify"
)

func runUI(application *app.App, onQuit func()) {
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		onQuit()
	}()

	systray.Run(func() {
		systray.SetIcon(icon.ICO())
		systray.SetTitle(brand.Name)
		systray.SetTooltip(brand.Tooltip)

		mStatus := systray.AddMenuItem(brand.Name+" — Ready", brand.Description)
		mStatus.Disable()
		mSend := systray.AddMenuItem("Send  (Ctrl+Shift+C)", "Send clipboard files to peer")
		mSend.Disable()
		mPaste := systray.AddMenuItem("Paste (Ctrl+Shift+V)", "Paste received files to active folder")
		mPaste.Disable()
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit", "Stop "+brand.Name)
		_ = mSend
		_ = mPaste

		go func() {
			<-mQuit.ClickedCh
			onQuit()
		}()
		go func() {
			if err := application.Run(); err != nil {
				notify.Alert(brand.Name, fmt.Sprintf("Agent stopped: %v", err))
				systray.Quit()
			}
		}()
	}, nil)
}
