//go:build windows

package instance

import (
	"syscall"

	"golang.org/x/sys/windows"
)

const mutexName = "Global\\FileNet.Agent.SingleInstance"

func acquirePlatform() (func(), error) {
	name, err := syscall.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		return nil, err
	}
	if windows.GetLastError() == windows.ERROR_ALREADY_EXISTS {
		_ = windows.CloseHandle(handle)
		return nil, AlreadyRunningError()
	}
	return func() { _ = windows.CloseHandle(handle) }, nil
}
