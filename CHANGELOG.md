# Changelog

## Unreleased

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
