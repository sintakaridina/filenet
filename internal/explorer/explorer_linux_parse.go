package explorer

import (
	"os"
	"strconv"
	"strings"

	"github.com/network-drive/network-drive/internal/paths"
)

func pickLocationFromWindows(windows map[string][]string, activeKey string) (string, bool) {
	if len(windows) == 0 {
		return "", false
	}

	activeKey = strings.TrimSpace(activeKey)
	if activeKey != "" {
		if uris, ok := windows[activeKey]; ok {
			if path, ok := firstLocalPath(uris); ok {
				return path, true
			}
		}
		if xid, err := strconv.ParseUint(activeKey, 10, 64); err == nil {
			hexKey := "0x" + strconv.FormatUint(xid, 16)
			if uris, ok := windows[hexKey]; ok {
				if path, ok := firstLocalPath(uris); ok {
					return path, true
				}
			}
		}
	}

	if len(windows) == 1 {
		for _, uris := range windows {
			if path, ok := firstLocalPath(uris); ok {
				return path, true
			}
		}
	}

	return "", false
}

func firstLocalPath(uris []string) (string, bool) {
	for _, uri := range uris {
		path, ok := paths.FileURIToLocal(uri)
		if !ok {
			continue
		}
		st, err := os.Stat(path)
		if err == nil && st.IsDir() {
			return path, true
		}
	}
	return "", false
}

func parseGDBusASAS(output string) map[string][]string {
	output = strings.TrimSpace(output)
	if !strings.HasPrefix(output, "({") {
		return nil
	}
	inner := strings.TrimPrefix(output, "({")
	inner = strings.TrimSuffix(inner, "})")
	inner = strings.TrimSpace(inner)
	if inner == "" {
		return nil
	}

	result := make(map[string][]string)
	entries := splitTopLevelEntries(inner)
	for _, entry := range entries {
		key, uris, ok := parseASASEntry(entry)
		if !ok {
			continue
		}
		result[key] = uris
	}
	return result
}

func splitTopLevelEntries(s string) []string {
	var entries []string
	depth := 0
	start := 0
	for i, ch := range s {
		switch ch {
		case '<':
			depth++
		case '>':
			depth--
		case ',':
			if depth == 0 {
				entries = append(entries, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if start < len(s) {
		entries = append(entries, strings.TrimSpace(s[start:]))
	}
	return entries
}

func parseASASEntry(entry string) (string, []string, bool) {
	colon := strings.Index(entry, ":")
	if colon < 0 {
		return "", nil, false
	}
	keyPart := strings.TrimSpace(entry[:colon])
	valuePart := strings.TrimSpace(entry[colon+1:])

	key := strings.Trim(keyPart, "'")
	if strings.HasPrefix(key, "0x") {
		if xid, err := strconv.ParseUint(key[2:], 16, 64); err == nil {
			key = strconv.FormatUint(xid, 10)
		}
	}

	valuePart = strings.TrimPrefix(valuePart, "<")
	valuePart = strings.TrimSuffix(valuePart, ">")
	valuePart = strings.TrimPrefix(valuePart, "[")
	valuePart = strings.TrimSuffix(valuePart, "]")
	var uris []string
	for _, part := range strings.Split(valuePart, ",") {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, "'")
		if part != "" {
			uris = append(uris, part)
		}
	}
	if key == "" || len(uris) == 0 {
		return "", nil, false
	}
	return key, uris, true
}

func parseGDBusAS(output string) []string {
	output = strings.TrimSpace(output)
	start := strings.Index(output, "([")
	if start < 0 {
		return nil
	}
	rest := output[start+2:]
	end := strings.Index(rest, "]")
	if end < 0 {
		return nil
	}
	inner := rest[:end]
	var uris []string
	for _, part := range strings.Split(inner, ",") {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, "'")
		if part != "" {
			uris = append(uris, part)
		}
	}
	return uris
}
