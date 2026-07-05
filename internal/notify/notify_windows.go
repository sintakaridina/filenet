//go:build windows

package notify

import (
	"syscall"
	"unsafe"

	"github.com/network-drive/network-drive/internal/brand"
)

func init() {
	setWindowsAppUserModelID(brand.Name)
}

var procSetAppUserModelID = syscall.NewLazyDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID")

func setWindowsAppUserModelID(id string) {
	utf16, err := syscall.UTF16PtrFromString(id)
	if err != nil {
		return
	}
	_, _, _ = procSetAppUserModelID.Call(uintptr(unsafe.Pointer(utf16)))
}
