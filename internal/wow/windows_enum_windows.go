//go:build windows

package wow

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func findWindowTitleContains(substr string) (windows.Handle, error) {
	substr = strings.ToLower(substr)
	var found uintptr
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if !isWindowVisible(hwnd) {
			return 1
		}
		var buf [256]uint16
		_, _, _ = procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
		title := windows.UTF16ToString(buf[:])
		if strings.Contains(strings.ToLower(title), substr) {
			found = hwnd
			return 0
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	if found == 0 {
		return 0, windows.ERROR_INVALID_WINDOW_HANDLE
	}
	return windows.Handle(found), nil
}

func listWindowsTitleContains(substr string) []windows.Handle {
	substr = strings.ToLower(substr)
	var out []windows.Handle
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if !isWindowVisible(hwnd) {
			return 1
		}
		var buf [256]uint16
		_, _, _ = procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
		title := windows.UTF16ToString(buf[:])
		if strings.Contains(strings.ToLower(title), substr) {
			out = append(out, windows.Handle(hwnd))
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return out
}
