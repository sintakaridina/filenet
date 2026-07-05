package paths

import (
	"net/url"
	"path/filepath"
	"strings"
)

// FileURIToLocal converts file:///... or file://host/... to a local filesystem path.
func FileURIToLocal(uri string) (string, bool) {
	uri = strings.TrimSpace(uri)
	if uri == "" {
		return "", false
	}
	if strings.HasPrefix(uri, "file://") {
		u, err := url.Parse(uri)
		if err != nil || u.Scheme != "file" {
			return "", false
		}
		path := u.Path
		if path == "" && u.Opaque != "" {
			path = u.Opaque
		}
		if len(path) >= 3 && path[0] == '/' && path[2] == ':' {
			path = path[1:]
		}
		path, err = url.PathUnescape(path)
		if err != nil {
			return "", false
		}
		return filepath.Clean(path), true
	}
	if strings.HasPrefix(uri, "file:") {
		return FileURIToLocal("file://" + strings.TrimPrefix(uri, "file:"))
	}
	if filepath.IsAbs(uri) {
		return filepath.Clean(uri), true
	}
	return "", false
}
