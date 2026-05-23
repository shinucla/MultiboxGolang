# MultiboxGolang

Windows multibox controller for **World of Warcraft 3.3.5a (WotLK)**. Launches multiple clients from `config.json`, submits login credentials, tiles windows, and exposes global hotkeys for focus cycling and slash-command broadcast. Realm and character selection are manual. Includes **MultiboxControl**, an in-game addon for follow/assist coordination.

## Requirements

- Windows (game clients + Win32 automation)
- Go 1.22+ (build from WSL/Linux via cross-compile)
- WoW 3.3.5a at the path configured in `config.json`

## Quick start

1. Copy `config.json.example` to `config.json` and edit account credentials and timing.
2. Build:

```bash
make windows
```

3. Deploy to Windows (optional from WSL):

```bash
make deploy
```

4. On Windows, install the addon once:

```powershell
cd C:\MultiboxGolang
.\multibox.exe -deploy-addon -validate
```

Or copy `addon/MultiboxControl` to:

`C:\D_Drive\Games\World of Warcraft - WOTLK 3.3.5a\Interface\AddOns\MultiboxControl`

5. Run:

```powershell
.\multibox.exe -config config.json
```

## config.json

| Section | Purpose |
|---------|---------|
| `wow_exe` | Path to `Wow.exe` |
| `wow_dir` | WoW install root (addon deploy) |
| `layout` | Grid tile size/position per `window_slot` |
| `controls` | Global hotkeys and slash commands sent to clients |
| `timing` | Delays for launch, login, and gap before next client |
| `accounts` | Credentials and role (`leader`/`follower`) for hotkey targeting |

### Default hotkeys

| Hotkey | Action |
|--------|--------|
| Ctrl+G | Toggle nav key sync (W/A/S/D/Q/E) to followers (leader window only) |
| Ctrl+F | Sync followers to follow leader (leader window only) |
| Ctrl+R | Sync follower focus to leader focus (leader window only) |
| Ctrl+M | Sync follower mount state to leader (leader window only) |
| F11 | Focus next client |
| F10 | Focus leader |
| F8 | All clients: `/mb follow` |
| F9 | All clients: `/mb assist` |
| Ctrl+F8 | All clients: `/mb stop` |

Customize under `controls.commands` and `controls.*_hotkey`.

## In-game addon (MultiboxControl)

Slash commands:

- `/mb follow <name>` — follow a party member or named player
- `/mb assist` — assist focus or target
- `/mb syncfocus` — leader broadcasts focus unit name to party followers
- `/mb syncmount` — leader broadcasts mounted/dismounted state to party followers
- `/mb stop` — stop follow loop
- `/mb role leader|follower` — set role for addon party sync
- `/mb broadcast` — leader tells party addons to follow leader

Party members with the addon sync via addon message prefix `MBCTRL`.

## CLI

```
multibox.exe -config config.json   # launch and run
multibox.exe -validate             # check config
multibox.exe -deploy-addon         # copy addon into wow_dir
multibox.exe -version
```

## Makefile targets

| Target | Description |
|--------|-------------|
| `make windows` | Build `dist/multibox.exe` |
| `make addon` | Stage addon under `dist/addon/` |
| `make deploy` | Copy build to `/mnt/c/MultiboxGolang` |
| `make test` | Run Go tests |
| `make clean` | Remove `dist/` |

## Notes

- Each client is launched in order: credentials are submitted, then the next account starts after `timing.between_clients_sec`.
- Realm and character selection are manual in each client while others continue launching.
- After launch the app keeps running. With the **leader** window focused, almost all keystrokes are mirrored to followers automatically. **W, A, S, D, Q, E** stay on the leader only until you press **Ctrl+G** to turn nav sync on (press **Ctrl+G** again to turn it off). Press **Ctrl+F** to make followers follow the leader. Press **Ctrl+R** to set every follower’s WoW focus to match the leader’s current focus. Press **Ctrl+M** to match every follower’s mount state to the leader (mounted or dismounted). Party, addon roles, and redeployed addon required for sync hotkeys.
- Form a party in-game so follower addons receive leader broadcasts.
- Set roles in-game with `/mb role leader` on the main and `/mb role follower` on alts when everyone is in the world.

## Project layout

```
cmd/multibox/           CLI entrypoint
internal/config/        config.json model
internal/multibox/      session manager, hotkeys, addon deploy
internal/login/         login screen credentials only
internal/wow/           Win32 window/input/hotkey (windows build)
addon/MultiboxControl/  WotLK 3.3.5a addon
```
