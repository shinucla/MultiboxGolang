//go:build !windows

package wow

import (
	"errors"
	"time"
)

type stubPlatform struct{}

func NewPlatform() Platform { return stubPlatform{} }

func (stubPlatform) Start(string) (uint32, error) {
	return 0, errors.New("multibox requires Windows; build with: make windows")
}

func (stubPlatform) WaitForWindow(uint32, string, time.Duration) (Handle, error) {
	return 0, errors.New("multibox requires Windows")
}

func (stubPlatform) Move(Handle, int, int, int, int) error {
	return errors.New("multibox requires Windows")
}

func (stubPlatform) Focus(Handle) error {
	return errors.New("multibox requires Windows")
}

func (stubPlatform) ListByTitle(string) []Handle { return nil }

func (stubPlatform) Register(int, string) error {
	return errors.New("multibox requires Windows")
}

func (stubPlatform) Run(func(int)) error {
	return errors.New("multibox requires Windows")
}

func (stubPlatform) Stop() {}

func (stubPlatform) NewInput(Handle) TextInput { return nil }
