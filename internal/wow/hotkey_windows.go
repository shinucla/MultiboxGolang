//go:build windows

package wow

import (
	"fmt"
	"strings"
	"sync"
	"unsafe"
)

type hotkeyLoop struct {
	mu      sync.Mutex
	ids     map[int]struct{}
	stopCh  chan struct{}
	running bool
}

func newHotkeyLoop() *hotkeyLoop {
	return &hotkeyLoop{ids: make(map[int]struct{})}
}

func parseHotkey(spec string) (mod, vk uint32, err error) {
	spec = strings.TrimSpace(spec)
	parts := strings.Split(spec, "+")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		switch strings.ToLower(p) {
		case "ctrl", "control":
			mod |= modControl
		case "alt":
			mod |= modAlt
		case "shift":
			mod |= modShift
		default:
			if vk != 0 {
				return 0, 0, fmt.Errorf("invalid hotkey %q", spec)
			}
			vk, err = keyNameToVK(p)
			if err != nil {
				return 0, 0, err
			}
		}
	}
	if vk == 0 {
		return 0, 0, fmt.Errorf("hotkey missing key: %q", spec)
	}
	return mod, vk, nil
}

func keyNameToVK(name string) (uint32, error) {
	u := strings.ToUpper(name)
	if len(u) >= 2 && u[0] == 'F' {
		var n int
		if _, err := fmt.Sscanf(u, "F%d", &n); err != nil || n < 1 || n > 24 {
			return 0, fmt.Errorf("unsupported function key %q", name)
		}
		return uint32(vkF1 + (n - 1)), nil
	}
	if len(u) == 1 && u[0] >= 'A' && u[0] <= 'Z' {
		return uint32(vkA + (u[0] - 'A')), nil
	}
	return 0, fmt.Errorf("unsupported key %q", name)
}

func (h *hotkeyLoop) register(id int, spec string) error {
	mod, vk, err := parseHotkey(spec)
	if err != nil {
		return err
	}
	r0, _, err := procRegisterHotKey.Call(0, uintptr(id), uintptr(mod), uintptr(vk))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return fmt.Errorf("RegisterHotKey(%q): %w", spec, err)
		}
		return fmt.Errorf("RegisterHotKey(%q) failed (already registered?)", spec)
	}
	h.mu.Lock()
	h.ids[id] = struct{}{}
	h.mu.Unlock()
	return nil
}

func (h *hotkeyLoop) run(callback func(id int)) error {
	h.mu.Lock()
	if h.running {
		h.mu.Unlock()
		return fmt.Errorf("hotkey loop already running")
	}
	h.running = true
	h.stopCh = make(chan struct{})
	h.mu.Unlock()

	var m msg
	for {
		select {
		case <-h.stopCh:
			return nil
		default:
		}
		r0, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r0) <= 0 {
			return nil
		}
		if m.Message == 0x0312 { // WM_HOTKEY
			callback(int(m.WParam))
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (h *hotkeyLoop) stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id := range h.ids {
		_, _, _ = procUnregisterHotKey.Call(0, uintptr(id))
	}
	h.ids = make(map[int]struct{})
	if h.running && h.stopCh != nil {
		close(h.stopCh)
		_, _, _ = procPostQuitMessage.Call(0)
	}
	h.running = false
}
