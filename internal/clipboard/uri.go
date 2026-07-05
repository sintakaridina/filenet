package clipboard

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/network-drive/network-drive/internal/paths"
)

func normalizeClipboardPath(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("empty path")
	}
	if path, ok := paths.FileURIToLocal(s); ok {
		return path, nil
	}
	if strings.HasPrefix(s, "/") || strings.Contains(s, ":\\") {
		return filepath.Clean(s), nil
	}
	return "", fmt.Errorf("invalid path: %s", s)
}

func normalizeClipboardPaths(items []string) ([]string, error) {
	out := make([]string, 0, len(items))
	for _, p := range items {
		normalized, err := normalizeClipboardPath(p)
		if err != nil {
			return nil, err
		}
		out = append(out, normalized)
	}
	return out, nil
}

func parseURIList(text string) ([]string, error) {
	var result []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if path, ok := paths.FileURIToLocal(line); ok {
			result = append(result, path)
			continue
		}
		u, err := url.Parse(line)
		if err != nil {
			return nil, err
		}
		if u.Scheme != "file" {
			continue
		}
		path, err := url.PathUnescape(u.Path)
		if err != nil {
			return nil, err
		}
		result = append(result, filepath.Clean(path))
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no file URIs in clipboard")
	}
	return result, nil
}
