# Agentchi on Windows

Windows 11 (WebView2 is built in; Windows 10 needs the WebView2 runtime). Same Mochi, same panel and cards, same settings.

## Install

Run `agentchi-<version>-windows-amd64-setup.exe` (per user, no admin rights; it is not code signed, so SmartScreen
asks once: **More info, Run anyway**). Tick *Connect Claude* to add the hooks. Or unzip `agentchi-<version>-windows-amd64.zip`
anywhere and run `agentchi.exe hooks install` from a terminal, then `agentchi.exe`.

`agentchi.exe` is a GUI program, so PowerShell does not wait for it: output of `agentchi.exe hooks status` may appear after the
prompt. Use `Start-Process -Wait -NoNewWindow .\agentchi.exe hooks,status` for a clean run.

## How it connects

| Agent | Hook | Why |
|---|---|---|
| Claude desktop (Code tab) and `claude` CLI | `type: "http"` hooks posting to `http://127.0.0.1:47821` | No shell, curl or python needed. The dock reads the transcript itself for token totals. The Allow/Deny and question cards answer in the HTTP response |
| Codex (ChatGPT desktop, Codex CLI) | a command that runs `agentchi-hook.exe event|permission --agent codex` | Codex runs hooks as commands. Trust them once with `/hooks` |

`agentchi hooks install|uninstall|status [--agent codex]` work as on Linux and write the files under `%USERPROFILE%\.claude` and
`%USERPROFILE%\.codex`. Your other hooks are kept and a `.agentchi.bak` backup is saved.

Not on Windows yet: the status line quota (the desktop app has no status line), `--ssh` hooks on a server work as before (needs the
OpenSSH client that ships with Windows), WSL needs mirrored networking (not covered by the installer).

## How it differs inside

- Click-through uses a window region (`SetWindowRgn`) of the pet, panel and toast rectangles instead of the GTK input shape.
- Notifications are Windows toasts (Wails notifications service).
- Settings and state live in `%APPDATA%\agentchi`.

## Build

`packaging/build-windows.sh [version]` cross-builds from Linux (no cgo): zip and NSIS setup in `dist/`. It needs `go`, `zip`, `makensis`.
`rsrc_windows_amd64.syso` (icon id 3 and manifest) comes from `packaging/windows/gensyso.go`.
