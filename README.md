# Agentchi

A tiny pixel pet that floats on your desktop and shows what your AI coding agents are doing.
Working, waiting for you, done, or failed: glance at the pet instead of watching windows.

- Always-on-top, transparent, frameless, draggable, remembers where you put it
- Hover or click the pet for the session list; toast + desktop notification when a session needs you, finishes or fails
- Reads Claude Code hooks (Codex later)
- Linux first (Linux Mint / Ubuntu X11). Go + [Wails v3](https://v3.wails.io)

> Status: early. Pet window, session panel, toasts, desktop notifications and hook intake work.
> Remote servers work through an SSH tunnel: `agentchi hooks install --ssh my-server` (see [docs](docs/claude-hooks.md)). Allow/Deny is on the [roadmap](docs/ROADMAP.md).

## Run

```bash
make deps   # GTK3 + WebKitGTK 4.1 dev packages and notify-send (Debian/Ubuntu/Mint)
make run
```

Needs Go (the module asks for a recent toolchain; Go downloads it automatically when `GOTOOLCHAIN=auto`).

In another terminal, drive the pet with fake events:

```bash
scripts/demo.sh                       # walks through every state
scripts/fake-event.sh need            # or one state at a time
```

To connect real Claude Code sessions see [docs/claude-hooks.md](docs/claude-hooks.md).

Environment: `AGENTCHI_ADDR` (listen address), `AGENTCHI_LANG=vi|en` (UI language, defaults to `LANG`), `AGENTCHI_NOTIFY=0` (turn off desktop notifications).

## How it works

```
Claude Code hook --POST /event--> 127.0.0.1:47821 --> state.Store --> /api/state --> pet (HTML/CSS/JS)
```

The pet always shows the most urgent session: need > error > working > done > sleep.

## Layout

| Path | What |
|---|---|
| `main.go` | Wails window and local servers |
| `internal/state` | session store and priority |
| `internal/hook` | Claude Code hook payload to event |
| `internal/server` | `/event`, `/api/state`, `/api/window` |
| `internal/notify` | desktop notifications via `notify-send` |
| `internal/config` | saved window position |
| `frontend/` | pet UI, sprites, font |
| `docs/` | design rules, roadmap, hook setup |

## Licence

Code: MIT. Pet art and UI kit: CC0. Font Mochi Grid: SIL OFL 1.1. See [LICENSE](LICENSE).
