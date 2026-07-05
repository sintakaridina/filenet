//go:build linux && cgo

package hotkey

import (
	"fmt"
	"strings"

	hk "golang.design/x/hotkey"
)

type Manager struct {
	sendKey  *hk.Hotkey
	pasteKey *hk.Hotkey
	sendCh   chan struct{}
	pasteCh  chan struct{}
}

func New(sendSpec, pasteSpec string) (*Manager, error) {
	sendMods, sendKey, err := parseSpec(sendSpec)
	if err != nil {
		return nil, fmt.Errorf("parse send hotkey: %w", err)
	}
	pasteMods, pasteKey, err := parseSpec(pasteSpec)
	if err != nil {
		return nil, fmt.Errorf("parse paste hotkey: %w", err)
	}

	sendHK := hk.New(sendMods, sendKey)
	pasteHK := hk.New(pasteMods, pasteKey)

	m := &Manager{
		sendKey:  sendHK,
		pasteKey: pasteHK,
		sendCh:   make(chan struct{}, 1),
		pasteCh:  make(chan struct{}, 1),
	}

	if err := sendHK.Register(); err != nil {
		return nil, fmt.Errorf("register send hotkey: %w", err)
	}
	if err := pasteHK.Register(); err != nil {
		_ = sendHK.Unregister()
		return nil, fmt.Errorf("register paste hotkey: %w", err)
	}

	go func() {
		for range sendHK.Keydown() {
			select {
			case m.sendCh <- struct{}{}:
			default:
			}
		}
	}()
	go func() {
		for range pasteHK.Keydown() {
			select {
			case m.pasteCh <- struct{}{}:
			default:
			}
		}
	}()

	return m, nil
}

func (m *Manager) Send() <-chan struct{}  { return m.sendCh }
func (m *Manager) Paste() <-chan struct{} { return m.pasteCh }

func (m *Manager) Close() {
	_ = m.sendKey.Unregister()
	_ = m.pasteKey.Unregister()
}

func parseSpec(spec string) ([]hk.Modifier, hk.Key, error) {
	parts := strings.Split(strings.ToLower(spec), "+")
	if len(parts) < 2 {
		return nil, 0, fmt.Errorf("invalid hotkey: %s", spec)
	}
	var mods []hk.Modifier
	for _, p := range parts[:len(parts)-1] {
		switch p {
		case "ctrl", "control":
			mods = append(mods, hk.ModCtrl)
		case "shift":
			mods = append(mods, hk.ModShift)
		case "alt":
			mods = append(mods, hk.Mod2)
		default:
			return nil, 0, fmt.Errorf("unknown modifier: %s", p)
		}
	}
	key, err := parseKey(parts[len(parts)-1])
	if err != nil {
		return nil, 0, err
	}
	return mods, key, nil
}

func parseKey(s string) (hk.Key, error) {
	if len(s) == 1 {
		ch := strings.ToUpper(s)[0]
		return hk.Key(ch), nil
	}
	return 0, fmt.Errorf("unknown key: %s", s)
}
