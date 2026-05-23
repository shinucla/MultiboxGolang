//go:build windows

package wow

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	kernel32                = windows.NewLazySystemDLL("kernel32.dll")
	procSetForeground       = user32.NewProc("SetForegroundWindow")
	procFindWindowW         = user32.NewProc("FindWindowW")
	procEnumWindows         = user32.NewProc("EnumWindows")
	procGetWindowTextW      = user32.NewProc("GetWindowTextW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procMoveWindow          = user32.NewProc("MoveWindow")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procIsWindowVisible     = user32.NewProc("IsWindowVisible")
	procRegisterHotKey      = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey    = user32.NewProc("UnregisterHotKey")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procKeybdEvent          = user32.NewProc("keybd_event")
	procMouseEvent          = user32.NewProc("mouse_event")
	procClientToScreen      = user32.NewProc("ClientToScreen")
	procSetCursorPos        = user32.NewProc("SetCursorPos")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procScreenToClient      = user32.NewProc("ScreenToClient")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procPostMessageW        = user32.NewProc("PostMessageW")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procGetAncestor         = user32.NewProc("GetAncestor")
	procSetWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type msg struct {
	HWnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

func findWindowByTitle(title string) (windows.Handle, error) {
	ptr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0, err
	}
	r0, _, err := procFindWindowW.Call(0, uintptr(unsafe.Pointer(ptr)))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return 0, err
		}
		return 0, windows.ERROR_INVALID_WINDOW_HANDLE
	}
	return windows.Handle(r0), nil
}

func findWindowForPID(pid uint32) (windows.Handle, error) {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if !isWindowVisible(hwnd) {
			return 1
		}
		var windowPID uint32
		_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&windowPID)))
		if windowPID != pid {
			return 1
		}
		var buf [256]uint16
		_, _, _ = procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
		title := windows.UTF16ToString(buf[:])
		if title == "" {
			return 1
		}
		found = hwnd
		return 0
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	if found == 0 {
		return 0, windows.ERROR_INVALID_WINDOW_HANDLE
	}
	return windows.Handle(found), nil
}

func isWindowVisible(hwnd uintptr) bool {
	r0, _, _ := procIsWindowVisible.Call(hwnd)
	return r0 != 0
}

func moveWindow(hwnd windows.Handle, x, y, w, h int) error {
	r0, _, err := procMoveWindow.Call(
		uintptr(hwnd),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		1, // repaint
	)
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
		return fmt.Errorf("MoveWindow failed")
	}
	return nil
}

func focusWindow(hwnd windows.Handle) error {
	r0, _, err := procSetForeground.Call(uintptr(hwnd))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
		return windows.ERROR_INVALID_WINDOW_HANDLE
	}
	return nil
}

func foregroundWindow() windows.Handle {
	r0, _, _ := procGetForegroundWindow.Call()
	return windows.Handle(r0)
}
