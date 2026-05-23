//go:build windows

package wow

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

type winPlatform struct {
	hotkeys *hotkeyLoop
}

func NewPlatform() Platform {
	return &winPlatform{hotkeys: newHotkeyLoop()}
}

func (p *winPlatform) Start(exePath string) (uint32, error) {
	if _, err := os.Stat(exePath); err != nil {
		return 0, fmt.Errorf("wow exe not found at %q: %w", exePath, err)
	}
	dir := filepath.Dir(exePath)
	cmd := exec.Command(exePath)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: false}
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start wow: %w", err)
	}
	return uint32(cmd.Process.Pid), nil
}

func (p *winPlatform) WaitForWindow(pid uint32, titleHint string, timeout time.Duration) (Handle, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if hwnd, err := findWindowForPID(pid); err == nil {
			return Handle(hwnd), nil
		}
		if titleHint != "" {
			if hwnd, err := findWindowByTitle(titleHint); err == nil {
				return Handle(hwnd), nil
			}
			if hwnd, err := findWindowTitleContains(titleHint); err == nil {
				return Handle(hwnd), nil
			}
		}
		lastErr = fmt.Errorf("no window yet for pid %d", pid)
		time.Sleep(500 * time.Millisecond)
	}
	if lastErr != nil {
		return 0, fmt.Errorf("wait for window: %w (timeout %s)", lastErr, timeout)
	}
	return 0, fmt.Errorf("wait for window: timed out after %s", timeout)
}

func (p *winPlatform) Move(hwnd Handle, x, y, w, h int) error {
	return moveWindow(windows.Handle(hwnd), x, y, w, h)
}

func (p *winPlatform) Focus(hwnd Handle) error {
	return focusWindow(windows.Handle(hwnd))
}

func (p *winPlatform) ListByTitle(substr string) []Handle {
	wins := listWindowsTitleContains(substr)
	out := make([]Handle, len(wins))
	for i, h := range wins {
		out[i] = Handle(h)
	}
	return out
}

func (p *winPlatform) Register(id int, hotkey string) error {
	return p.hotkeys.register(id, hotkey)
}

func (p *winPlatform) Run(callback func(id int)) error {
	return p.hotkeys.run(callback)
}

func (p *winPlatform) Stop() {
	StopMulticast()
	p.hotkeys.stop()
}

func (p *winPlatform) NewInput(hwnd Handle) TextInput {
	return NewWindowInput(windows.Handle(hwnd))
}
