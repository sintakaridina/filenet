//go:build linux

package clipboard

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/atotto/clipboard"
)

type platformReader struct{}

func newPlatformReader() Reader {
	return &platformReader{}
}

func (p *platformReader) FilePaths() ([]string, error) {
	if paths, err := readGnomeCopiedFiles(); err == nil && len(paths) > 0 {
		return normalizeClipboardPaths(paths)
	}
	if paths, err := readURIList(); err == nil && len(paths) > 0 {
		return paths, nil
	}
	return nil, fmt.Errorf("clipboard does not contain files; copy files with Ctrl+C first")
}

func readGnomeCopiedFiles() ([]string, error) {
	out, err := exec.Command("xclip", "-selection", "clipboard", "-t", "x-special/gnome-copied-files", "-o").Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) < 2 || lines[0] != "copy" {
		return nil, fmt.Errorf("unexpected gnome-copied-files format")
	}
	var paths []string
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		paths = append(paths, line)
	}
	return paths, nil
}

func readURIList() ([]string, error) {
	text, err := clipboard.ReadAll()
	if err != nil {
		out, xerr := exec.Command("xclip", "-selection", "clipboard", "-t", "text/uri-list", "-o").Output()
		if xerr != nil {
			return nil, err
		}
		text = string(out)
	}
	return parseURIList(text)
}
