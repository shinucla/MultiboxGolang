//go:build windows

package wow

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const keyeventfKeyup = 0x0002

type point struct {
	X int32
	Y int32
}

type WindowInput struct {
	hwnd windows.Handle
}

func NewWindowInput(hwnd windows.Handle) *WindowInput {
	return &WindowInput{hwnd: hwnd}
}

func (k *WindowInput) HWND() windows.Handle { return k.hwnd }

func (k *WindowInput) Focus() error {
	return focusWindow(k.hwnd)
}

func (k *WindowInput) TypeText(text string, delay time.Duration) error {
	if err := k.Focus(); err != nil {
		return err
	}
	waitPreAction()
	for _, r := range text {
		if err := pressRune(r); err != nil {
			return err
		}
		time.Sleep(delay)
	}
	return nil
}

func (k *WindowInput) PressEnter(delay time.Duration) error {
	return pressSpecial(vkReturn, delay)
}

func (k *WindowInput) ClickClient(clientX, clientY int) error {
	return k.clickClient(clientX, clientY)
}

func (k *WindowInput) DoubleClickClient(clientX, clientY int) error {
	return k.doubleClickClient(clientX, clientY)
}

func (k *WindowInput) PressTab(delay time.Duration) error {
	return pressSpecial(vkTab, delay)
}

func (k *WindowInput) clickClient(clientX, clientY int) error {
	if err := k.moveCursorClient(clientX, clientY); err != nil {
		return err
	}
	waitPreAction()
	return k.clickAtCursor()
}

func (k *WindowInput) doubleClickClient(clientX, clientY int) error {
	if err := k.moveCursorClient(clientX, clientY); err != nil {
		return err
	}
	waitPreAction()
	if err := k.clickAtCursor(); err != nil {
		return err
	}
	time.Sleep(80 * time.Millisecond)
	return k.clickAtCursor()
}

func (k *WindowInput) moveCursorClient(clientX, clientY int) error {
	if err := k.Focus(); err != nil {
		return err
	}
	pt := point{X: int32(clientX), Y: int32(clientY)}
	r0, _, err := procClientToScreen.Call(uintptr(k.hwnd), uintptr(unsafe.Pointer(&pt)))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
		return windows.ERROR_INVALID_WINDOW_HANDLE
	}
	if _, _, err := procSetCursorPos.Call(uintptr(pt.X), uintptr(pt.Y)); err != nil {
		if err.Error() != "The operation completed successfully." {
			return err
		}
	}
	return nil
}

func (k *WindowInput) clickAtCursor() error {
	if err := mouseButton(mouseeventfLeftDown); err != nil {
		return err
	}
	return mouseButton(mouseeventfLeftUp)
}

func pressRune(r rune) error {
	vk, shift := charToVK(r)
	if shift {
		if err := keyDown(vkShift); err != nil {
			return err
		}
	}
	if err := tapVK(vk); err != nil {
		if shift {
			_ = keyUp(vkShift)
		}
		return err
	}
	if shift {
		return keyUp(vkShift)
	}
	return nil
}

func charToVK(r rune) (byte, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return byte(vkA + (r - 'a')), false
	case r >= 'A' && r <= 'Z':
		return byte(vkA + (r - 'A')), true
	case r >= '0' && r <= '9':
		return byte(vk0 + (r - '0')), false
	case r == '@':
		return byte(vk0 + 2), true
	case r == '/':
		return vkOEM2, false
	case r == ' ':
		return vkSpace, false
	case r == '.':
		return vkOEMPeriod, false
	case r == '-':
		return vkOEMMinus, false
	case r == '_':
		return vkOEMMinus, true
	default:
		return byte(r), false
	}
}

func tapVK(vk byte) error {
	if err := keyDown(vk); err != nil {
		return err
	}
	return keyUp(vk)
}

func keyDown(vk byte) error  { return keybd(vk, 0) }
func keyUp(vk byte) error     { return keybd(vk, keyeventfKeyup) }

func keybd(vk byte, flags uint32) error {
	r0, _, err := procKeybdEvent.Call(uintptr(vk), 0, uintptr(flags), 0)
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
	}
	return nil
}

func pressSpecial(vk byte, delay time.Duration) error {
	waitPreAction()
	if err := tapVK(vk); err != nil {
		return err
	}
	time.Sleep(delay)
	return nil
}

const (
	mouseeventfLeftDown = 0x0002
	mouseeventfLeftUp   = 0x0004
)

func mouseButton(flags uint32) error {
	r0, _, err := procMouseEvent.Call(uintptr(flags), 0, 0, 0, 0)
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
	}
	return nil
}
