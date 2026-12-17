# Changelog

## 0.6.0 (2026-12-17)

- Pet themes: Mochi (default), Honey Giraffe and Jelly Cat. Each theme is a full pet plus its own UI kit (panel, badges, toasts) and colours, in `frontend/assets/themes/<name>`. Pick one in Settings or the tray menu
- 8-bit sounds (Web Audio, no sound files) for needs you, done, error, tunnel down / back and a click on the pet. Settings has Off / Low / Mid (default) / High; picking a level plays a sample
- Pet size now goes up to 5x (160 px) and 6x (192 px)
- Settings and tray menu have the new Theme and 8-bit sound choices; `settings.json` gains `theme` and `sound`, `POST /api/settings` takes `Theme` and `Sound`

## 0.5.0 (2026-12-17)

- Codex CLI support: `agentchi hooks install|uninstall|status --agent codex [--ssh HOST]` manages `~/.codex/hooks.json` (other hooks kept). Codex sessions show working / needs you / done, with the reply summary in the toast; Allow / Deny works through Codex's `PermissionRequest` hook. Codex asks you to trust new hooks once: run `/hooks` in Codex after installing. See docs/codex-hooks.md
- Each session in the panel, toast and permission card carries a small CC (Claude Code) or CX (Codex) tag in the Mochi palette
- `/event` and `/permission` take an optional `agent=codex` query parameter (default Claude Code)
- GNOME on Wayland: on a Wayland session the app starts GTK with the X11 backend (XWayland) so the window stays on top, keeps its position, flips and lets clicks through, as on X11. It is also shown on every workspace and left out of Alt+Tab. `AGENTCHI_BACKEND=x11|wayland|auto` overrides; a `GDK_BACKEND` you set is respected
- `E2E_WAYLAND=1 scripts/e2e-x11.sh` runs the end-to-end checks on a headless mutter (GNOME's compositor)

## 0.4.0

- Reply summary: when a session finishes, the toast (two lines) and the desktop notification show the first meaningful sentence of Claude's last message instead of "Finished". Markdown is stripped (code blocks, headings, bullets, links, bold, tables); the toast cuts it with an ellipsis, the notification keeps up to 200 characters. It comes from the `Stop` payload, so it works for SSH servers too. No model or API key
- Quick replies: when Claude asks a question with `AskUserQuestion`, the dock shows the options and a text box. Pick an option (several for multi-select) or type free text; the answer goes back as `updatedInput.answers`. "Reply in terminal" gives the question back. Several questions are asked one after another
- `agentchi hooks install` (also `--ssh HOST`) adds a `PreToolUse` hook that matches only `AskUserQuestion`. A `PermissionRequest` that carries a question is answered the same way
- Hint in the session list when a hook is missing, on this machine or on an SSH server (checked read-only every 10 minutes), with the command to run
- Run `agentchi hooks install` again after updating (and with `--ssh HOST`); restart open Claude sessions

## 0.3.0

- Allow / Deny from the dock: `agentchi hooks install` (also `--ssh HOST`) adds a blocking `PermissionRequest` hook. While Claude Code waits for permission, a card shows the tool and command with **Allow**, **Deny** and the options Claude Code suggests ("Always allow ...", "Switch mode to ..."); a suggestion is returned to Claude Code as `updatedPermissions`. Requests queue (1/2, ...)
- No answer in about 110 s, Agentchi not running, tunnel down, or an answer given in the terminal first: the hook prints nothing and Claude Code asks in the terminal as before; the card goes away when the session moves on
- Answers cannot come through the SSH tunnel: `/ui/permissions` is served only to the dock's own window, not on the hook port
- Peek: click a session in the panel to see the agent's last message (from the `Stop` hook's `last_assistant_message`)
- The session list is no longer rebuilt on every refresh, so clicks are not lost and the peek keeps its scroll position
- `scripts/e2e-x11.sh` also clicks Allow, Deny and a suggestion on a real card
- Run `agentchi hooks install` again after updating (and with `--ssh HOST` for servers); it adds only the new hook

## 0.2.0

- Settings: language (Tiếng Việt / English) and Mochi size (2x, 3x, 4x) are picked from a Settings button on the session panel, by a left click on the tray icon, or from the tray menu; saved in ~/.config/agentchi/settings.json. The language also applies to notifications and the tray
- Clicking Mochi while the panel is open closes it; the panel opens on hover, and the Settings button keeps it open

- Tray icon (StatusNotifier, works on Linux Mint Cinnamon, KDE and others) with the five design-kit state icons. Left click shows or hides Mochi; the menu has the session summary, the SSH tunnel count, Show/Hide and Quit. `AGENTCHI_TRAY=0` turns it off
- The session panel and toasts flip when Mochi sits near a screen edge: down when it is near the top, to the right when it is near the left edge (toasts then use the left-tail art). The panel stays on Mochi's own monitor, so it works across several screens, and a drag that ends near an edge re-flips an open panel
- Click-through: only Mochi, the panel and the toast take the mouse; the rest of the transparent window lets clicks reach the windows below (X11 input shape)
- `scripts/e2e-x11.sh` checks click-through and flipping on a throwaway X server
- Toast text that is too long (e.g. a long project name and host) is now cut with an ellipsis inside the frame instead of running over its border
- Clicking Mochi again to unpin the session panel now closes it even while the pointer is still over Mochi

## 0.1.2

- SSH tunnels: ssh is now stopped (whole process group) when Agentchi quits, including on Ctrl+C, `kill` and terminal close, so it no longer keeps the remote port after a restart
- If the remote port is still held (`remote port forwarding failed`), Agentchi stops the stale sshd that holds it (only an sshd, never another program) and retries
- Two host entries that resolve to the same server (e.g. `box` and `root@box`) are skipped with a warning, and `hosts add` refuses them
- `agentchi <unknown>` now prints usage and exits 2 instead of starting the app

## 0.1.1

- Drag Mochi anywhere on screen: reliable drag (Wails' own drag handler never ran in the page), the drag pose plays while you hold it, a plain click still pokes and pins the panel
- The pet is pulled back inside the nearest monitor when dropped off screen, and on start if the saved spot no longer exists
- App icons now come from the design kit (32 to 512 px); tray and notification icons are in `packaging/icons/` for later

## 0.1.0

First release.

- Always-on-top Mochi pet, session panel, toasts and desktop notifications for Claude Code sessions
- Local hooks installer and SSH reverse tunnels to remote servers (`agentchi hooks install --ssh HOST`)
- Tunnel status in the panel, with a toast and notification when a tunnel stays down or comes back
- `.deb` package for Debian, Ubuntu and Linux Mint (amd64, X11)
