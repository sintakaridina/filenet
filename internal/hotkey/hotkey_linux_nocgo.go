//go:build linux && !cgo

package hotkey

import "fmt"

type Manager struct {
	sendCh  chan struct{}
	pasteCh chan struct{}
}

func New(_, _ string) (*Manager, error) {
	return nil, fmt.Errorf("hotkeys require CGO on Linux; build with: CGO_ENABLED=1 go build ./cmd/network-drive")
}

func (m *Manager) Send() <-chan struct{}  { return m.sendCh }
func (m *Manager) Paste() <-chan struct{} { return m.pasteCh }
func (m *Manager) Close()                   {}
