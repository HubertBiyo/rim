# Rim for Windows

A local-first, minimal Windows edge monitor for AI coding tool quotas (Codex, Antigravity, Claude Code, Cursor, Copilot, and more).

Forked and evolved from [feicai922/Pulse-win](https://github.com/feicai922/Pulse-win) (inspired by [qunqin24/Pulse](https://github.com/qunqin24/Pulse)), licensed under [Apache-2.0](LICENSE).

## What Rim adds

- **Antigravity 2.42+ HTTP fallback**: reads `httpPort` from `~/.gemini/*/daemon/*.json` when `httpsPort` is `0`, keeping live quota monitoring working across language server updates.
- **Minimal 44px docked rail**: compact ring geometry, slim `3×52` auto-collapse sliver, and subtle idle dimming (`82%` idle / `100%` on hover).
- **Calm semantic palette**: `#56C296` clear teal-green (`> 25%` left), `#E8B254` amber (`10%–25%` left), `#E05A54` coral red (`≤ 10%` left or exhausted), over translucent dark charcoal with subtle border and `18%` transparent ring tracks.
- **System-aware behavior**: automatic light/dark surface (`surface: "auto"`), fullscreen auto-hide, independent `%APPDATA%\Rim` config (with one-time migration from `%APPDATA%\Pulse`), and `--summary` / `--json` CLI output.

## Build & Run

Requires Go (Windows amd64):

```powershell
cd windows
go test ./...
go build -ldflags "-H windowsgui -s -w" -o Rim.exe .
```

CLI flags:

```text
Rim.exe            Start floating edge panel and system tray monitor
Rim.exe --json     Print cached usage readings as JSON without fetching
Rim.exe --summary  Print a single-line quota summary from cache
Rim.exe --uninstall
```

## Roadmap

- [x] P0: Independent `%APPDATA%\Rim` config & startup identity, public README with Apache-2.0 attribution
- [x] P1: Fullscreen auto-hide, Windows system light/dark auto mode, `--summary` CLI output
- [ ] P2: Local usage history sparklines, Antigravity source selector, reset notifications
- [ ] P3: Multi-account rings, local token/cost summary, tray-only mode, GitHub Actions release pipeline
