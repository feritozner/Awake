# Awake

Awake is a lightweight, zero-dependency Windows system tray utility written in Go that prevents idle-sensitive applications, remote desktop sessions, and displays from going into sleep or "away" mode. When your mouse remains inactive for a configurable period (10 seconds by default), Awake smoothly moves the cursor to the center of the screen and traces a slow, gentle circular loading motion. The moment you touch your mouse, it immediately yields control and resets the inactivity timer with near-zero CPU and memory overhead.

## Building

Awake uses pure Go and native Win32 syscalls (`CGO_ENABLED=0`), so it compiles into a single standalone `.exe` from both Windows and Linux environments without any external libraries or C toolchains.

### On Windows (PowerShell / CMD)

```powershell
go build -ldflags="-s -w -H=windowsgui" -o Awake.exe ./cmd/awake
```

### On Linux / WSL (Cross-Compile for Windows)

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w -H=windowsgui" -o Awake.exe ./cmd/awake
```

> `-H=windowsgui` builds Awake as a pure background GUI application so no console window opens when launched.

## Usage

1. **Launch:** Double-click `Awake.exe`. No terminal window opens; an icon appears in the bottom-right Windows System Tray (check the hidden icons `^` overflow menu on Windows 11 if needed).
2. **Automatic Operation:**
   - While you use your mouse normally, Awake stays passive in the background.
   - After the configured inactivity period (**10 seconds** by default), the cursor moves to the center of the primary screen and slowly rotates in a circle.
   - Move your physical mouse at any time to immediately stop the rotation and take back control.
3. **System Tray Menu:** Click or right-click the tray icon to open the control menu:
   - **Status Indicator:** Displays `Awake: Running` (green spinner icon) or `Awake: Stopped` (amber pause icon) along with the active idle timeout.
   - **Start / Stop:** Resume or pause monitoring at any time (`0%` CPU while stopped).
   - **Idle Timeout:** Choose how long the mouse must remain idle before spinning starts (`10s` default, `15s`, `30s`, `45s`, `1m`, `2m`, `3m`, or `5m`).
   - **Exit:** Cleanly remove the tray icon and close the application.

## Project Structure

```text
Awake/
├── cmd/
│   └── awake/
│       └── main.go      # Application entrypoint & signal handling
├── internal/
│   ├── config/          # Idle timeout presets & defaults (10s to 5m)
│   ├── spinner/         # Inactivity watcher & screen-centered circular motion
│   ├── tray/            # Windows system tray window, menus & dynamic icons
│   └── winapi/          # Low-level Win32 API bindings (user32/shell32/gdi32/kernel32)
├── go.mod
├── LICENSE
└── README.md
```

## Disclaimer

- **Online Games & Anti-Cheat Systems:** Awake generates synthetic mouse input via the Windows `SendInput` API (`LLMHF_INJECTED`) and moves the cursor in a regular mathematical pattern. Anti-cheat solutions (such as Riot Vanguard, Easy Anti-Cheat, BattlEye, FACEIT AC, RICOCHET, and VAC) may flag synthetic input or automated movement as macroing or anti-AFK automation. **Always stop or exit Awake before launching online or anti-cheat-protected games.** The author assumes no responsibility for game kicks, suspensions, or account bans.
- **Corporate Environments, EDR & Policy Compliance:** Endpoint Detection and Response (EDR), DLP, and employee monitoring tools may detect synthetic mouse movement or sleep-prevention calls (`SetThreadExecutionState`). Preventing automatic screen lock or idle timeouts may violate your organization's Acceptable Use Policy (AUP) or security compliance rules. Use this tool only on systems where you have explicit authorization. The author is not liable for any disciplinary, legal, or policy-related consequences resulting from its use.

## License

This project is licensed under the [MIT License](LICENSE) — provided **"AS IS"**, without warranty or liability of any kind.
