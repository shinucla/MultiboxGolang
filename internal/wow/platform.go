package wow

import (
	"time"
)

// TextInput sends keyboard/mouse actions to a WoW window.
type TextInput interface {
	TypeText(text string, delay time.Duration) error
	PressEnter(delay time.Duration) error
	PressTab(delay time.Duration) error
	ClickClient(clientX, clientY int) error
	DoubleClickClient(clientX, clientY int) error
}

// Launcher starts WoW processes and resolves their main window handles.
type Launcher interface {
	Start(exePath string) (pid uint32, err error)
	WaitForWindow(pid uint32, titleHint string, timeout time.Duration) (Handle, error)
}

// WindowOps moves and focuses game windows.
type WindowOps interface {
	Move(hwnd Handle, x, y, w, h int) error
	Focus(hwnd Handle) error
	ListByTitle(substr string) []Handle
}

// HotkeyListener registers global hotkeys and invokes callbacks by id.
type HotkeyListener interface {
	Register(id int, hotkey string) error
	Run(callback func(id int)) error
	Stop()
}

// Platform bundles Windows-specific helpers used by the multibox manager.
type Platform interface {
	Launcher
	WindowOps
	HotkeyListener
	NewInput(hwnd Handle) TextInput
}
