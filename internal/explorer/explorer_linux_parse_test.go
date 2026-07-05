package explorer

import (
	"path/filepath"
	"testing"
)

func fileURI(t *testing.T, dir string) string {
	t.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	slash := filepath.ToSlash(abs)
	if len(slash) >= 2 && slash[1] == ':' {
		return "file:///" + slash
	}
	return "file://" + slash
}

func TestPickLocationFromWindowsDBusPath(t *testing.T) {
	dir := t.TempDir()
	windows := map[string][]string{
		"/org/gnome/Nautilus/window/1": {fileURI(t, dir)},
		"/org/gnome/Nautilus/window/2": {fileURI(t, t.TempDir())},
	}
	path, ok := pickLocationFromWindows(windows, "/org/gnome/Nautilus/window/1")
	if !ok || path != dir {
		t.Fatalf("got %q ok=%v want %q", path, ok, dir)
	}
}

func TestParseGDBusASAS(t *testing.T) {
	out := "({'83886083': <['file:///home/sinta/Documents']>, '/org/gnome/Nautilus/window/1': <['file:///home/sinta/Downloads']>},)"
	m := parseGDBusASAS(out)
	if len(m) != 2 {
		t.Fatalf("expected 2 entries, got %d: %v", len(m), m)
	}
	if _, ok := m["83886083"]; !ok {
		t.Fatalf("missing xid key: %v", m)
	}
}

func TestPickLocationFromWindowsByXID(t *testing.T) {
	dir := t.TempDir()
	windows := map[string][]string{
		"83886083": {fileURI(t, dir)},
		"83886084": {fileURI(t, t.TempDir())},
	}
	path, ok := pickLocationFromWindows(windows, "83886083")
	if !ok || path != dir {
		t.Fatalf("got %q ok=%v want %q", path, ok, dir)
	}
}

func TestPickLocationSingleWindow(t *testing.T) {
	dir := t.TempDir()
	windows := map[string][]string{
		"/org/gnome/Nautilus/window/1": {fileURI(t, dir)},
	}
	path, ok := pickLocationFromWindows(windows, "99999999")
	if !ok || path != dir {
		t.Fatalf("got %q ok=%v want %q", path, ok, dir)
	}
}

func TestParseGDBusAS(t *testing.T) {
	out := "(['file:///home/sinta/Documents', 'file:///home/sinta/Downloads'],)"
	uris := parseGDBusAS(out)
	if len(uris) != 2 {
		t.Fatalf("expected 2 uris, got %v", uris)
	}
}

func TestParseASASEntryHexKey(t *testing.T) {
	key, uris, ok := parseASASEntry("'0x5000003': <['file:///tmp']>")
	if !ok || key != "83886083" || uris[0] != "file:///tmp" {
		t.Fatalf("got key=%q uris=%v ok=%v", key, uris, ok)
	}
}
