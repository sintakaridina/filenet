//go:build linux

package explorer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/network-drive/network-drive/internal/paths"
)

func activeFolderPlatform() (string, bool) {
	// D-Bus first — works on Wayland where xdotool does not.
	if path, ok := nautilusViaActiveWindow(); ok {
		return path, true
	}
	if path, ok := nautilusOpenWindowsWithLocations(); ok {
		return path, true
	}
	if path, ok := nautilusOpenLocations(); ok {
		return path, true
	}
	if isFileManagerFocused() {
		if path, ok := nautilusFromWindowTitle(); ok {
			return path, true
		}
	}
	return "", false
}

// nautilusViaActiveWindow uses GTK's active-window property (Wayland-safe).
func nautilusViaActiveWindow() (string, bool) {
	activePath := nautilusActiveWindowObjectPath()
	if activePath == "" {
		return "", false
	}

	windows := loadOpenWindowsWithLocations()
	if uris, ok := windows[activePath]; ok {
		if path, ok := firstLocalPath(uris); ok {
			return path, true
		}
	}
	return "", false
}

func nautilusActiveWindowObjectPath() string {
	v, err := dbusProperty("org.gnome.Nautilus", "/org/gnome/Nautilus", "org.gtk.Application", "active-window")
	if err != nil {
		return ""
	}
	if p := variantToObjectPath(v); p != "" && p != "/" {
		return p
	}
	return ""
}

func loadOpenWindowsWithLocations() map[string][]string {
	windows := map[string][]string{}
	if prop, err := dbusProperty("org.gnome.Nautilus", "/org/freedesktop/FileManager1",
		"org.freedesktop.FileManager1", "OpenWindowsWithLocations"); err == nil {
		windows = dbusASASToMap(prop)
	}
	if len(windows) == 0 {
		out := runOutput("gdbus", "call", "--session",
			"--dest", "org.gnome.Nautilus",
			"--object-path", "/org/freedesktop/FileManager1",
			"--method", "org.freedesktop.DBus.Properties.Get",
			"org.freedesktop.FileManager1", "OpenWindowsWithLocations")
		windows = parseGDBusASAS(out)
	}
	return windows
}

func isFileManagerFocused() bool {
	class := strings.ToLower(strings.TrimSpace(runOutput("xdotool", "getactivewindow", "getwindowclassname")))
	name := strings.ToLower(strings.TrimSpace(runOutput("xdotool", "getactivewindow", "getwindowname")))
	if class == "" && name == "" {
		// xdotool unavailable (common on Wayland) — don't block detection.
		return false
	}
	for _, hint := range []string{"nautilus", "thunar", "dolphin", "nemo", "org.gnome.nautilus", "files"} {
		if strings.Contains(class, hint) || strings.Contains(name, hint) {
			return true
		}
	}
	return false
}

func nautilusOpenWindowsWithLocations() (string, bool) {
	windows := loadOpenWindowsWithLocations()
	if len(windows) == 0 {
		return "", false
	}

	// GTK active window path (Wayland).
	if activePath := nautilusActiveWindowObjectPath(); activePath != "" {
		if path, ok := pickLocationFromWindows(windows, activePath); ok {
			return path, true
		}
	}

	// X11 window id via xdotool.
	activeXID := runOutput("xdotool", "getactivewindow")
	if path, ok := pickLocationFromWindows(windows, activeXID); ok {
		return path, true
	}

	if activeXID != "" {
		for _, win := range strings.Fields(runOutput("xdotool", "search", "--onlyvisible", "--class", "Nautilus")) {
			if win == activeXID {
				if path, ok := pickLocationFromWindows(windows, win); ok {
					return path, true
				}
			}
		}
	}

	// Single open window — safe default when focus cannot be detected.
	if len(windows) == 1 {
		for _, uris := range windows {
			return firstLocalPath(uris)
		}
	}

	return "", false
}

func nautilusOpenLocations() (string, bool) {
	var uris []string
	if prop, err := dbusProperty("org.gnome.Nautilus", "/org/freedesktop/FileManager1",
		"org.freedesktop.FileManager1", "OpenLocations"); err == nil {
		uris = dbusASToStrings(prop)
	} else {
		out := runOutput("gdbus", "call", "--session",
			"--dest", "org.gnome.Nautilus",
			"--object-path", "/org/freedesktop/FileManager1",
			"--method", "org.freedesktop.DBus.Properties.Get",
			"org.freedesktop.FileManager1", "OpenLocations")
		uris = parseGDBusAS(out)
	}

	if len(uris) == 1 {
		return firstLocalPath(uris)
	}
	// Prefer the last opened local folder.
	for i := len(uris) - 1; i >= 0; i-- {
		if path, ok := fileURIToLocal(uris[i]); ok && isUsableDir(path) {
			return path, true
		}
	}
	return "", false
}

func nautilusFromWindowTitle() (string, bool) {
	title := strings.TrimSpace(runOutput("xdotool", "getactivewindow", "getwindowname"))
	if title == "" {
		return "", false
	}

	for _, sep := range []string{" — ", " - ", " – "} {
		if strings.Contains(title, sep) {
			candidate := strings.TrimSpace(strings.Split(title, sep)[0])
			if strings.HasPrefix(candidate, "/") && isUsableDir(candidate) {
				return candidate, true
			}
		}
	}

	prop, err := dbusProperty("org.gnome.Nautilus", "/org/freedesktop/FileManager1",
		"org.freedesktop.FileManager1", "OpenLocations")
	if err != nil {
		return "", false
	}
	for _, uri := range dbusASToStrings(prop) {
		path, ok := fileURIToLocal(uri)
		if !ok {
			continue
		}
		if strings.EqualFold(title, pathBase(path)) {
			return path, true
		}
	}
	return "", false
}

func dbusProperty(dest, objectPath, iface, prop string) (dbus.Variant, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return dbus.Variant{}, err
	}
	defer conn.Close()

	obj := conn.Object(dest, dbus.ObjectPath(objectPath))
	var variant dbus.Variant
	err = obj.Call("org.freedesktop.DBus.Properties.Get", 0, iface, prop).Store(&variant)
	return variant, err
}

func variantToObjectPath(v dbus.Variant) string {
	switch val := v.Value().(type) {
	case dbus.ObjectPath:
		return string(val)
	case string:
		return val
	case dbus.Variant:
		return variantToObjectPath(val)
	}
	return ""
}

func dbusASASToMap(v dbus.Variant) map[string][]string {
	result := make(map[string][]string)
	switch m := v.Value().(type) {
	case map[string][]string:
		for k, v := range m {
			result[normalizeWindowKey(k)] = v
		}
		return result
	case map[string]dbus.Variant:
		for key, val := range m {
			result[normalizeWindowKey(key)] = variantToStrings(val)
		}
	case map[string]interface{}:
		for key, val := range m {
			result[normalizeWindowKey(key)] = interfaceToStrings(val)
		}
	}
	return result
}

func normalizeWindowKey(key string) string {
	key = strings.TrimSpace(key)
	if strings.HasPrefix(key, "/") {
		return key
	}
	return normalizeXIDKey(key)
}

func dbusASToStrings(v dbus.Variant) []string {
	switch s := v.Value().(type) {
	case []string:
		return s
	case []interface{}:
		return interfaceToStrings(s)
	case dbus.Variant:
		return dbusASToStrings(s)
	}
	return nil
}

func variantToStrings(v dbus.Variant) []string {
	return interfaceToStrings(v.Value())
}

func interfaceToStrings(v interface{}) []string {
	switch s := v.(type) {
	case []string:
		return s
	case []interface{}:
		var out []string
		for _, item := range s {
			if str, ok := item.(string); ok {
				out = append(out, str)
			}
		}
		return out
	}
	return nil
}

func normalizeXIDKey(key string) string {
	key = strings.TrimSpace(key)
	if strings.HasPrefix(key, "0x") {
		if xid, err := strconv.ParseUint(key[2:], 16, 64); err == nil {
			return strconv.FormatUint(xid, 10)
		}
	}
	return key
}

func fileURIToLocal(uri string) (string, bool) {
	return paths.FileURIToLocal(uri)
}

func isUsableDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func pathBase(path string) string {
	path = strings.TrimRight(path, "/")
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

func runOutput(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func downloadsFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "/tmp"
	}
	return filepath.Join(home, "Downloads")
}
