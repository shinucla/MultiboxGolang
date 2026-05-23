//go:build windows

package wow

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	whKeyboardLL       = 13
	wmKeydown          = 0x0100
	wmKeyup            = 0x0101
	wmSyskeydown       = 0x0104
	wmSyskeyup         = 0x0105
	llkhfinjected      = 0x00000010
	llkhfUp            = 0x00000080
	gaRoot             = 2
)

type kbDLLHookStruct struct {
	VKCode    uint32
	ScanCode  uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

// KeyEvent is a keyboard action observed on the leader window.
type KeyEvent struct {
	VK       uint32
	ScanCode uint32
	Extended bool
	KeyUp    bool
}

type multicastState struct {
	master    windows.Handle
	slaves    []windows.Handle
	navSync   atomic.Bool // when true, W/A/S/D/Q/E also replicate to slaves
	handler   func(KeyEvent) (swallow bool)
	hook      windows.Handle
	ctrlDown  atomic.Bool
	proc      uintptr
}

var globalMulticast *multicastState

func StartMulticast(master Handle, slaves []Handle, handler func(KeyEvent) (swallow bool)) error {
	if handler == nil {
		return fmt.Errorf("multicast handler is nil")
	}
	s := &multicastState{
		master:  windows.Handle(master),
		handler: handler,
	}
	for _, h := range slaves {
		s.slaves = append(s.slaves, windows.Handle(h))
	}
	s.proc = syscall.NewCallback(keyboardHookProc)
	hook, _, err := procSetWindowsHookEx.Call(
		whKeyboardLL,
		s.proc,
		0,
		0,
	)
	if hook == 0 {
		return fmt.Errorf("SetWindowsHookEx: %w", err)
	}
	s.hook = windows.Handle(hook)
	globalMulticast = s
	return nil
}

func StopMulticast() {
	if globalMulticast == nil {
		return
	}
	if globalMulticast.hook != 0 {
		_, _, _ = procUnhookWindowsHookEx.Call(uintptr(globalMulticast.hook))
		globalMulticast.hook = 0
	}
	globalMulticast = nil
}

func NavKeysSyncEnabled() bool {
	if globalMulticast == nil {
		return false
	}
	return globalMulticast.navSync.Load()
}

func SetNavKeysSyncEnabled(on bool) {
	if globalMulticast != nil {
		globalMulticast.navSync.Store(on)
	}
}

func isNavKey(vk uint32) bool {
	switch vk {
	case vkW, vkA, vkS, vkD, vkQ, vkE:
		return true
	default:
		return false
	}
}

func shouldReplicateKey(vk uint32) bool {
	if globalMulticast == nil {
		return false
	}
	if isNavKey(vk) {
		return globalMulticast.navSync.Load()
	}
	return true
}

func CtrlDown() bool {
	if globalMulticast == nil {
		return false
	}
	return globalMulticast.ctrlDown.Load()
}

func keyboardHookProc(code int, wParam uintptr, lParam uintptr) uintptr {
	if code < 0 || globalMulticast == nil {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}
	kbd := (*kbDLLHookStruct)(unsafe.Pointer(lParam))
	if kbd.Flags&llkhfinjected != 0 {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}

	event := KeyEvent{
		VK:       kbd.VKCode,
		ScanCode: kbd.ScanCode,
		Extended: kbd.Flags&llkhfExtended != 0,
		KeyUp:    kbd.Flags&llkhfUp != 0,
	}

	switch event.VK {
	case vkLControl, vkRControl, vkControl:
		globalMulticast.ctrlDown.Store(!event.KeyUp)
	}

	if !isMasterForeground(globalMulticast.master) {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}

	swallow := globalMulticast.handler(event)
	if swallow {
		return 1
	}

	if shouldReplicateKey(event.VK) {
		replicateToSlaves(globalMulticast.slaves, event)
	}

	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}

func isMasterForeground(master windows.Handle) bool {
	fg := foregroundWindow()
	if fg == 0 {
		return false
	}
	if fg == master {
		return true
	}
	root, _, _ := procGetAncestor.Call(uintptr(fg), gaRoot)
	return windows.Handle(root) == master
}

func replicateToSlaves(slaves []windows.Handle, e KeyEvent) {
	msg := wmKeydown
	if e.KeyUp {
		msg = wmKeyup
	}
	// Alt combos often use syskey messages.
	if e.VK == vkMenu || e.VK == 0x12 {
		if e.KeyUp {
			msg = wmSyskeyup
		} else {
			msg = wmSyskeydown
		}
	}
	lp := keyLParam(e.ScanCode, e.Extended, e.KeyUp)
	for _, hwnd := range slaves {
		if hwnd == 0 {
			continue
		}
		_, _, _ = procSendMessageW.Call(
			uintptr(hwnd),
			uintptr(msg),
			uintptr(e.VK),
			lp,
		)
	}
}

func keyLParam(scanCode uint32, extended bool, up bool) uintptr {
	lp := uintptr(scanCode&0xFF) << 16
	if extended {
		lp |= 1 << 24
	}
	if up {
		lp |= 3 << 30
	}
	return lp
}

func IsToggleNavKeysSync(e KeyEvent, ctrlDown bool) bool {
	return !e.KeyUp && e.VK == vkG && ctrlDown
}

func IsSyncSlaveFollow(e KeyEvent, ctrlDown bool) bool {
	return !e.KeyUp && e.VK == vkF && ctrlDown
}

func IsSyncSlaveFocus(e KeyEvent, ctrlDown bool) bool {
	return !e.KeyUp && e.VK == vkR && ctrlDown
}

func IsSyncMount(e KeyEvent, ctrlDown bool) bool {
	return !e.KeyUp && e.VK == vkM && ctrlDown
}

const llkhfExtended = 0x00000001
