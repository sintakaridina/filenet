//go:build windows

package explorer

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func activeFolderPlatform() (string, bool) {
	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("Shell.Application")
	if err != nil {
		return "", false
	}
	defer unknown.Release()

	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return "", false
	}
	defer shell.Release()

	windows, err := oleutil.GetProperty(shell, "Windows")
	if err != nil {
		return "", false
	}
	defer windows.Clear()

	count, err := oleutil.GetProperty(windows.ToIDispatch(), "Count")
	if err != nil {
		return "", false
	}

	fg := getForegroundHWND()
	for i := int32(0); i < int32(count.Val); i++ {
		item, err := oleutil.CallMethod(windows.ToIDispatch(), "Item", i)
		if err != nil {
			continue
		}
		disp := item.ToIDispatch()
		hwnd, err := oleutil.GetProperty(disp, "HWND")
		if err != nil {
			disp.Release()
			continue
		}
		if uintptr(hwnd.Val) != fg {
			disp.Release()
			continue
		}
		doc, err := oleutil.GetProperty(disp, "Document")
		disp.Release()
		if err != nil {
			continue
		}
		folder, err := oleutil.GetProperty(doc.ToIDispatch(), "Folder")
		doc.Clear()
		if err != nil {
			continue
		}
		self, err := oleutil.GetProperty(folder.ToIDispatch(), "Self")
		folder.Clear()
		if err != nil {
			continue
		}
		path, err := oleutil.GetProperty(self.ToIDispatch(), "Path")
		self.Clear()
		if err != nil {
			continue
		}
		return path.ToString(), true
	}
	return "", false
}

func downloadsFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "C:\\Users\\Public\\Downloads"
	}
	return filepath.Join(home, "Downloads")
}

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
)

func getForegroundHWND() uintptr {
	r, _, _ := procGetForegroundWindow.Call()
	return r
}

// silence unused on some toolchains
var _ = unsafe.Pointer(nil)
