//go:build windows

package clipboard

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

const cfHDrop = 15

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard       = user32.NewProc("OpenClipboard")
	procCloseClipboard      = user32.NewProc("CloseClipboard")
	procIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	procGetClipboardData    = user32.NewProc("GetClipboardData")
	procGlobalLock          = kernel32.NewProc("GlobalLock")
	procGlobalUnlock        = kernel32.NewProc("GlobalUnlock")
)

type platformReader struct{}

func newPlatformReader() Reader {
	return &platformReader{}
}

type dropFiles struct {
	pFiles uint32
	x      int32
	y      int32
	fNC    int32
	fWide  int32
}

func (p *platformReader) FilePaths() ([]string, error) {
	r, _, err := procOpenClipboard.Call(0)
	if r == 0 {
		return nil, fmt.Errorf("open clipboard: %w", err)
	}
	defer procCloseClipboard.Call()

	r, _, _ = procIsClipboardFormatAvailable.Call(cfHDrop)
	if r == 0 {
		return nil, fmt.Errorf("clipboard does not contain files; copy files with Ctrl+C first")
	}

	h, _, err := procGetClipboardData.Call(cfHDrop)
	if h == 0 {
		return nil, fmt.Errorf("get clipboard data: %w", err)
	}

	ptr, _, err := procGlobalLock.Call(h)
	if ptr == 0 {
		return nil, fmt.Errorf("global lock: %w", err)
	}
	defer procGlobalUnlock.Call(h)

	df := (*dropFiles)(unsafe.Pointer(ptr))
	raw := unsafe.Pointer(uintptr(ptr) + uintptr(df.pFiles))

	var paths []string
	if df.fWide != 0 {
		paths = parseWideMultiString((*uint16)(raw))
	} else {
		paths = parseAnsiMultiString((*byte)(raw))
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("clipboard does not contain files; copy files with Ctrl+C first")
	}
	return paths, nil
}

func parseWideMultiString(p *uint16) []string {
	var paths []string
	for *p != 0 {
		start := p
		for *p != 0 {
			p = (*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 2))
		}
		n := int((uintptr(unsafe.Pointer(p)) - uintptr(unsafe.Pointer(start))) / 2)
		paths = append(paths, filepath.Clean(syscall.UTF16ToString(unsafe.Slice(start, n))))
		p = (*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 2))
	}
	return paths
}

func parseAnsiMultiString(start *byte) []string {
	var paths []string
	for *start != 0 {
		end := start
		for *end != 0 {
			end = (*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(end)) + 1))
		}
		s := string(unsafe.Slice(start, int(uintptr(unsafe.Pointer(end))-uintptr(unsafe.Pointer(start)))))
		paths = append(paths, filepath.Clean(s))
		start = (*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(end)) + 1))
	}
	return paths
}
