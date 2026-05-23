package multibox

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/shin/multibox/internal/config"
	"github.com/shin/multibox/internal/login"
	"github.com/shin/multibox/internal/wow"
)

const (
	hotkeyFocusNext = iota + 1
	hotkeyFocusLeader
	hotkeyCommandBase = 100
)

type Session struct {
	Index   int
	Account config.Account
	PID     uint32
	HWND    wow.Handle
	Input   wow.TextInput
}

type Manager struct {
	cfg         *config.Config
	platform    wow.Platform
	sessions    []*Session
	focusIdx    int
	navKeysSync bool
	projectRoot string
}

func NewManager(cfg *config.Config, platform wow.Platform, projectRoot string) *Manager {
	return &Manager{
		cfg:         cfg,
		platform:    platform,
		sessions:    make([]*Session, 0, len(cfg.Accounts)),
		projectRoot: projectRoot,
	}
}

func (m *Manager) DeployAddon() error {
	dest := m.cfg.AddonDestDir()
	if dest == "" {
		return fmt.Errorf("wow_dir is required to deploy addon")
	}
	src := m.cfg.AddonSourceDir(m.projectRoot)
	if err := copyTree(src, dest); err != nil {
		return fmt.Errorf("deploy addon: %w", err)
	}
	log.Printf("addon deployed to %s", dest)
	return nil
}

func (m *Manager) LaunchAll() error {
	for i, acc := range m.cfg.Accounts {
		log.Printf("launching [%s] — credentials only; select realm and character manually", acc.Label)
		pid, err := m.platform.Start(m.cfg.WowExe)
		if err != nil {
			return err
		}
		time.Sleep(m.cfg.Timing.AfterLaunch())
		hwnd, err := m.platform.WaitForWindow(pid, m.cfg.WindowTitle, 120*time.Second)
		if err != nil {
			return fmt.Errorf("account %q: %w", acc.Label, err)
		}
		s := &Session{
			Index:   i,
			Account: acc,
			PID:     pid,
			HWND:    hwnd,
			Input:   m.platform.NewInput(hwnd),
		}
		m.sessions = append(m.sessions, s)
		if err := m.placeWindow(s); err != nil {
			return err
		}
		if err := m.platform.Focus(s.HWND); err != nil {
			return fmt.Errorf("focus %q: %w", acc.Label, err)
		}
		if err := login.SubmitCredentials(s.Input, acc, m.cfg.Timing); err != nil {
			return fmt.Errorf("login %q: %w", acc.Label, err)
		}
		if i+1 < len(m.cfg.Accounts) {
			time.Sleep(m.cfg.Timing.BetweenClients())
		}
	}
	m.focusIdx = m.cfg.LeaderIndex()
	log.Println("all clients launched — app stays running")
	log.Println("focus leader window: keys multicast except WASDQE (Ctrl+G toggles nav sync), Ctrl+F follow, Ctrl+R focus, Ctrl+M mount")
	return nil
}

func (m *Manager) leaderSession() *Session {
	idx := m.cfg.LeaderIndex()
	if idx < 0 || idx >= len(m.sessions) {
		return nil
	}
	return m.sessions[idx]
}

func (m *Manager) slaveHandles() []wow.Handle {
	leaderIdx := m.cfg.LeaderIndex()
	var out []wow.Handle
	for i, s := range m.sessions {
		if i == leaderIdx {
			continue
		}
		out = append(out, s.HWND)
	}
	return out
}

func (m *Manager) placeWindow(s *Session) error {
	l := m.cfg.Layout
	slot := s.Account.WindowSlot
	cols := l.Cols()
	col := slot % cols
	row := slot / cols
	x := l.OriginX + col*(l.W()+l.GapX)
	y := l.OriginY + row*(l.H()+l.GapY)
	return m.platform.Move(s.HWND, x, y, l.W(), l.H())
}

func (m *Manager) RegisterHotkeys() error {
	if err := m.platform.Register(hotkeyFocusNext, m.cfg.Controls.FocusNextHotkey); err != nil {
		return err
	}
	if err := m.platform.Register(hotkeyFocusLeader, m.cfg.Controls.FocusLeaderHotkey); err != nil {
		return err
	}
	for i, cmd := range m.cfg.Controls.Commands {
		if cmd.Hotkey == "" {
			continue
		}
		if err := m.platform.Register(hotkeyCommandBase+i, cmd.Hotkey); err != nil {
			return fmt.Errorf("register command %q: %w", cmd.Name, err)
		}
	}
	return nil
}

func (m *Manager) Run() error {
	leader := m.leaderSession()
	if leader == nil {
		return fmt.Errorf("no leader session")
	}
	if err := wow.StartMulticast(leader.HWND, m.slaveHandles(), m.onKeyEvent); err != nil {
		return fmt.Errorf("multicast hook: %w", err)
	}
	defer wow.StopMulticast()

	log.Printf("leader: %q | slaves: %d | keystroke multicast on (WASDQE leader-only until Ctrl+G)",
		leader.Account.Label, len(m.slaveHandles()))
	log.Printf("hotkeys: focus next=%s focus leader=%s",
		m.cfg.Controls.FocusNextHotkey,
		m.cfg.Controls.FocusLeaderHotkey,
	)

	return m.platform.Run(m.onHotkey)
}

func (m *Manager) onKeyEvent(e wow.KeyEvent) bool {
	if wow.IsToggleNavKeysSync(e, wow.CtrlDown()) {
		m.navKeysSync = !m.navKeysSync
		wow.SetNavKeysSyncEnabled(m.navKeysSync)
		state := "OFF"
		if m.navKeysSync {
			state = "ON"
		}
		log.Printf("nav key sync (WASDQE): %s", state)
		return true
	}
	if wow.IsSyncSlaveFollow(e, wow.CtrlDown()) {
		m.syncSlaveFollow()
		return true
	}
	if wow.IsSyncSlaveFocus(e, wow.CtrlDown()) {
		m.syncSlaveFocus()
		return true
	}
	if wow.IsSyncMount(e, wow.CtrlDown()) {
		m.syncMount()
		return true
	}
	return false
}

func (m *Manager) syncSlaveFollow() {
	m.sendLeaderSlash("/mb broadcast", "sync slave follow")
}

func (m *Manager) syncSlaveFocus() {
	m.sendLeaderSlash("/mb syncfocus", "sync slave focus")
}

func (m *Manager) sendLeaderSlash(slash, label string) {
	leader := m.leaderSession()
	if leader == nil {
		return
	}
	if err := leader.Input.TypeText(slash, m.cfg.Timing.KeyDelay()); err != nil {
		log.Printf("%s: %v", label, err)
		return
	}
	if err := leader.Input.PressEnter(m.cfg.Timing.KeyDelay()); err != nil {
		log.Printf("%s enter: %v", label, err)
		return
	}
	log.Printf("%s: sent %s on leader", label, slash)
}

func (m *Manager) syncMount() {
	m.sendLeaderSlash("/mb syncmount", "sync mount")
}

func (m *Manager) onHotkey(id int) {
	switch id {
	case hotkeyFocusNext:
		if len(m.sessions) == 0 {
			return
		}
		m.focusIdx = (m.focusIdx + 1) % len(m.sessions)
		m.focusSession(m.focusIdx)
	case hotkeyFocusLeader:
		m.focusIdx = m.cfg.LeaderIndex()
		m.focusSession(m.focusIdx)
	default:
		if id >= hotkeyCommandBase {
			idx := id - hotkeyCommandBase
			if idx >= 0 && idx < len(m.cfg.Controls.Commands) {
				m.runCommand(m.cfg.Controls.Commands[idx])
			}
		}
	}
}

func (m *Manager) focusSession(idx int) {
	if idx < 0 || idx >= len(m.sessions) {
		return
	}
	s := m.sessions[idx]
	if err := m.platform.Focus(s.HWND); err != nil {
		log.Printf("focus %q: %v", s.Account.Label, err)
		return
	}
	log.Printf("focused %q", s.Account.Label)
}

func (m *Manager) runCommand(cmd config.CommandControl) {
	log.Printf("command %q -> %q", cmd.Name, cmd.Slash)
	for i, s := range m.sessions {
		if !cmd.All && s.Account.IsLeader() {
			continue
		}
		if err := s.Input.TypeText(cmd.Slash, m.cfg.Timing.KeyDelay()); err != nil {
			log.Printf("command on %q: %v", s.Account.Label, err)
			continue
		}
		if err := s.Input.PressEnter(m.cfg.Timing.KeyDelay()); err != nil {
			log.Printf("enter on %q: %v", s.Account.Label, err)
		}
		if i < len(m.sessions)-1 {
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func (m *Manager) Stop() {
	wow.StopMulticast()
	m.platform.Stop()
}

// RunHotkeyLoop is deprecated; use Run.
func (m *Manager) RunHotkeyLoop() error { return m.Run() }

func copyTree(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("addon source is not a directory: %s", src)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	return filepath.Walk(src, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if fi.IsDir() {
			return os.MkdirAll(target, fi.Mode())
		}
		return copyFile(path, target, fi.Mode())
	})
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
