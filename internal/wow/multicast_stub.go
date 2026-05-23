//go:build !windows

package wow

import "errors"

type KeyEvent struct {
	VK       uint32
	ScanCode uint32
	Extended bool
	KeyUp    bool
}

func StartMulticast(Handle, []Handle, func(KeyEvent) (swallow bool)) error {
	return errors.New("keyboard multicast requires Windows; build with: make windows")
}

func StopMulticast() {}

func MulticastEnabled() bool { return false }

func SetMulticastEnabled(bool) {}

func ShiftDown() bool { return false }

func IsToggleMulticast(KeyEvent, bool) bool { return false }
