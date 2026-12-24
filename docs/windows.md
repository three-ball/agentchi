# Agentchi on Windows

Windows 11 (WebView2 is built in; Windows 10 needs the WebView2 runtime). Same Mochi, same panel and cards, same settings.

## Install

Run `agentchi-<version>-windows-amd64-setup.exe` (per user, no admin rights; it is not code signed, so SmartScreen
asks once: **More info, Run anyway**). Tick *Connect Claude* to add the hooks. The installer is also the winget package. Or unzip `agentchi-<version>-windows-amd64.zip`
anywhere and run `agentchi.exe hooks install` from a terminal, then `agentchi.exe`.

`agentchi.exe` is a GUI program, so PowerShell does not wait for it: output of `agentchi.exe hooks status` may appear after the
prompt. Use `Start-Process -Wait -NoNewWindow .\agentchi.exe hooks,status` for a clean run.

## Install with winget (after the first Windows release)

```powershell
winget install three-ball.Agentchi
agentchi hooks install   # a silent install does not edit your agents' settings
```

winget checks the installer's SHA256 and does not show the SmartScreen prompt for packages of its own catalogue.
**Smart App Control** (some fresh Windows 11 installs) blocks every unsigned program however it was installed; there is no
per-app exception, so on such a PC Agentchi only runs with Smart App Control off, until it is signed.

Publishing a release: `packaging/winget.sh <version> <setup.exe>` writes the manifests to `dist/winget/`; open a PR with them
against [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs) after the release asset is public.

## How it connects

| Agent | Hook | Why |
|---|---|---|
| Claude desktop (Code tab) and `claude` CLI | `type: "http"` hooks posting to `http://127.0.0.1:47821` | No shell, curl or python needed. The dock reads the transcript itself for token totals. The Allow/Deny and question cards answer in the HTTP response |
| Codex (ChatGPT desktop, Codex CLI) | a command that runs `agentchi-hook.exe event|permission --agent codex` | Codex runs hooks as commands. Trust them once with `/hooks` |

`agentchi hooks install|uninstall|status [--agent codex]` work as on Linux and write the files under `%USERPROFILE%\.claude` and
`%USERPROFILE%\.codex`. Your other hooks are kept and a `.agentchi.bak` backup is saved.

**Codex not showing up?** `%APPDATA%\agentchi\hook.log` gets one line per hook run. No file means Codex never ran it (trust the hooks with `/hooks`); "cannot reach Agentchi" means the app was not running or the port differs.

Not on Windows yet: the status line quota (the desktop app has no status line), `--ssh` hooks on a server work as before (needs the
OpenSSH client that ships with Windows), WSL needs mirrored networking (not covered by the installer).

## How it differs inside

- Click-through uses a window region (`SetWindowRgn`) of the pet, panel and toast rectangles instead of the GTK input shape.
- Notifications are Mochi's own bubbles only; no Windows toasts. Set `AGENTCHI_NOTIFY=1` to get native toasts as well.
- Settings and state live in `%APPDATA%\agentchi`.

## Build

`packaging/build-windows.sh [version]` cross-builds from Linux (no cgo): zip and NSIS setup in `dist/`. It needs `go`, `zip`, `makensis`.
`rsrc_windows_amd64.syso` (icon id 3 and manifest) comes from `packaging/windows/gensyso.go`.
