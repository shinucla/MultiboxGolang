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

func NavKeysSyncEnabled() bool { return false }

func SetNavKeysSyncEnabled(bool) {}

func CtrlDown() bool { return false }

func IsToggleNavKeysSync(KeyEvent, bool) bool { return false }

func IsSyncSlaveFollow(KeyEvent, bool) bool { return false }

func IsSyncSlaveFocus(KeyEvent, bool) bool { return false }

func IsSyncMount(KeyEvent, bool) bool { return false }
