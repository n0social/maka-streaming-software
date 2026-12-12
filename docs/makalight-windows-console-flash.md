# Maka Studio Light — Windows console flash fix

## Symptom

A **console window** (often titled from `System32`, or flashing `powershell.exe` / `taskkill`) appearing briefly while the studio runs.

## Root cause

Several Windows helpers spawned **without** `CREATE_NO_WINDOW`:

- **Relay port cleanup** (`terminateStaleRelayListeners`) — repeated `powershell.exe` (`Get-NetTCPConnection`) and `taskkill.exe` on every relay **Start** / **Stop** (highest visibility at cold start).
- **Orphan relay detection** — `tasklist.exe` and `powershell.exe` during Verify / self-check.
- **GPU list** (Settings → video) — `powershell.exe` / `Get-CimInstance Win32_VideoController` (only had `HideWindow`, not `CREATE_NO_WINDOW`).
- **Window-audio worker** — `node.exe` loopback worker when capturing game audio.
- **Silent NSIS update** — `MakaLight-amd64-installer.exe /S` on in-app update install.

Relay **node.exe** was already hidden via `configureRelayChildProcess`.

## Fix

Shared `desktop-wails/internal/winproc` applies:

```text
syscall.SysProcAttr{ HideWindow: true, CreationFlags: CREATE_NO_WINDOW }
```

Use `winproc.Command` / `winproc.CommandContext` / `winproc.ApplyNoWindow` for all console-capable children.

## Manual verify (Windows)

1. Build or install a build containing this fix.
2. Launch Maka Studio Light and watch the taskbar for console flashes for **30–60 s** (relay auto-start + cleanup loop).
3. Open **Settings** → video tab (GPU enumeration).
4. Optionally start **game/window audio** on a window source.
5. Run **Verify system** (onboarding relay check).

No `cmd.exe` / `powershell.exe` / `node.exe` console should appear. `explorer.exe` from Reveal relay is intentionally a GUI shell open.

Set `MAKALIGHT_STARTUP_LOG=1` only affects logging, not consoles.