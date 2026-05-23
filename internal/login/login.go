package login

import (
	"fmt"
	"time"

	"github.com/shin/multibox/internal/config"
	"github.com/shin/multibox/internal/wow"
)

// SubmitCredentials types username and password at the login screen only.
// Realm and character selection are left to the user.
func SubmitCredentials(in wow.TextInput, acc config.Account, timing config.Timing) error {
	if in == nil {
		return fmt.Errorf("window input is nil")
	}
	time.Sleep(timing.BeforeLogin())
	if err := in.TypeText(acc.Username, timing.KeyDelay()); err != nil {
		return fmt.Errorf("type username: %w", err)
	}
	time.Sleep(timing.AfterUsername())
	if err := in.PressTab(timing.KeyDelay()); err != nil {
		return fmt.Errorf("tab to password: %w", err)
	}
	if err := in.TypeText(acc.Password, timing.KeyDelay()); err != nil {
		return fmt.Errorf("type password: %w", err)
	}
	time.Sleep(timing.AfterPassword())
	if err := in.PressEnter(timing.KeyDelay()); err != nil {
		return fmt.Errorf("submit login: %w", err)
	}
	time.Sleep(timing.AfterLoginSubmit())
	return nil
}
