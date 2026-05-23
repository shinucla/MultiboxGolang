package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Timing struct {
	BeforeLoginSec      int `json:"before_login_sec"`
	AfterLaunchSec      int `json:"after_launch_sec"`
	AfterUsernameSec    int `json:"after_username_sec"`
	AfterPasswordSec    int `json:"after_password_sec"`
	AfterLoginSubmitSec int `json:"after_login_submit_sec"`
	KeyDelayMs          int `json:"key_delay_ms"`
	BetweenClientsSec   int `json:"between_clients_sec"`
}

func (t Timing) BeforeLogin() time.Duration      { return sec(t.BeforeLoginSec, 5) }
func (t Timing) AfterLaunch() time.Duration      { return sec(t.AfterLaunchSec, 20) }
func (t Timing) AfterUsername() time.Duration    { return sec(t.AfterUsernameSec, 2) }
func (t Timing) AfterPassword() time.Duration    { return sec(t.AfterPasswordSec, 2) }
func (t Timing) AfterLoginSubmit() time.Duration { return sec(t.AfterLoginSubmitSec, 5) }
func (t Timing) KeyDelay() time.Duration {
	return time.Duration(def(t.KeyDelayMs, 80)) * time.Millisecond
}
func (t Timing) BetweenClients() time.Duration { return sec(t.BetweenClientsSec, 8) }

func sec(v, fallback int) time.Duration {
	if v <= 0 {
		v = fallback
	}
	return time.Duration(v) * time.Second
}

func def(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}

type Account struct {
	Label      string `json:"label"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Role       string `json:"role"` // leader | follower (for hotkey targeting)
	WindowSlot int    `json:"window_slot,omitempty"`
}

func (a Account) IsLeader() bool {
	return strings.EqualFold(a.Role, "leader")
}

type Layout struct {
	Columns int `json:"columns"`
	Width   int `json:"width"`
	Height  int `json:"height"`
	GapX    int `json:"gap_x"`
	GapY    int `json:"gap_y"`
	OriginX int `json:"origin_x"`
	OriginY int `json:"origin_y"`
}

func (l Layout) Cols() int {
	if l.Columns <= 0 {
		return 5
	}
	return l.Columns
}

func (l Layout) W() int {
	if l.Width <= 0 {
		return 400
	}
	return l.Width
}

func (l Layout) H() int {
	if l.Height <= 0 {
		return 300
	}
	return l.Height
}

type CommandControl struct {
	Name   string `json:"name"`
	Hotkey string `json:"hotkey"`
	Slash  string `json:"slash"`
	All    bool   `json:"all"` // send to every client; false = followers only
}

type Controls struct {
	FocusNextHotkey   string           `json:"focus_next_hotkey"`
	FocusLeaderHotkey string           `json:"focus_leader_hotkey"`
	Commands          []CommandControl `json:"commands"`
}

type Config struct {
	WowExe      string    `json:"wow_exe"`
	WowDir      string    `json:"wow_dir"`
	WindowTitle string    `json:"window_title"`
	Timing      Timing    `json:"timing"`
	Layout      Layout    `json:"layout"`
	Controls    Controls  `json:"controls"`
	Accounts    []Account `json:"accounts"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.WindowTitle == "" {
		c.WindowTitle = "World of Warcraft"
	}
	if c.Controls.FocusNextHotkey == "" {
		c.Controls.FocusNextHotkey = "F11"
	}
	if c.Controls.FocusLeaderHotkey == "" {
		c.Controls.FocusLeaderHotkey = "F10"
	}
	if len(c.Controls.Commands) == 0 {
		c.Controls.Commands = []CommandControl{
			{Name: "follow", Hotkey: "F8", Slash: "/mb follow", All: true},
			{Name: "assist", Hotkey: "F9", Slash: "/mb assist", All: true},
			{Name: "stop", Hotkey: "Ctrl+F8", Slash: "/mb stop", All: true},
		}
	}
	for i := range c.Accounts {
		if c.Accounts[i].Role == "" {
			if i == 0 {
				c.Accounts[i].Role = "leader"
			} else {
				c.Accounts[i].Role = "follower"
			}
		}
		if c.Accounts[i].Label == "" {
			c.Accounts[i].Label = fmt.Sprintf("account-%d", i+1)
		}
		if c.Accounts[i].WindowSlot == 0 {
			c.Accounts[i].WindowSlot = i
		}
	}
}

func (c *Config) Validate() error {
	if c.WowExe == "" {
		return fmt.Errorf("wow_exe is required")
	}
	if len(c.Accounts) == 0 {
		return fmt.Errorf("at least one account is required")
	}
	for i, acc := range c.Accounts {
		if acc.Username == "" {
			return fmt.Errorf("accounts[%d]: username is required", i)
		}
		if acc.Password == "" {
			return fmt.Errorf("accounts[%d]: password is required", i)
		}
	}
	return nil
}

func (c *Config) LeaderIndex() int {
	for i, acc := range c.Accounts {
		if acc.IsLeader() {
			return i
		}
	}
	return 0
}

func (c *Config) AddonSourceDir(projectRoot string) string {
	return filepath.Join(projectRoot, "addon", "MultiboxControl")
}

func (c *Config) AddonDestDir() string {
	if c.WowDir == "" {
		return ""
	}
	return filepath.Join(c.WowDir, "Interface", "AddOns", "MultiboxControl")
}
