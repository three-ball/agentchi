# Agentchi

A tiny pixel pet that floats on your desktop and shows what your AI coding agents are doing.
Working, waiting for you, done, or failed: glance at the pet instead of watching windows. Mochi also has moods: it gets hungry when nothing runs for a while, dozes off on a long turn, wears sunglasses when your tests pass, and reminds you to eat lunch and go home.

<p align="center"><img src="docs/images/demo.gif" alt="Mochi goes from sleeping to working, asks for you, then celebrates; the session list opens on hover" width="480"></p>

- Always-on-top, transparent, frameless, drag it anywhere on screen (it stays inside your monitors and remembers the spot)
- Tray icon that follows the state (Needs you / Error / Working / Done / Idle): left click shows or hides the pet, the menu has a summary, the SSH tunnel status and Quit
- Near a screen edge the session list and toasts open the other way, so they stay on the pet's monitor; the empty part of the window lets clicks through
- Hover or click the pet for the session list; toast + desktop notification when a session needs you, finishes or fails
- **Allow / Deny from the dock**: when Claude Code asks for permission, the dock shows the tool and command with Allow, Deny and the options Claude suggests (such as "Always allow ..."). Answer in the terminal instead and the card disappears
- **Reply summary**: when a session finishes, the toast and the desktop notification show the first sentence of Claude's answer (markdown stripped, no API key, no model) instead of just "Finished"
- **Quick replies**: when Claude asks a question (AskUserQuestion), the dock shows its options; pick one, several, or type free text
- The dock tells you to run `agentchi hooks install` again when a hook is missing, here or on an SSH server
- Click a session to peek at the agent's last message
- **Themes and sounds**: three pets (Mochi, Honey Giraffe, Jelly Cat), each with its own panel, badges, toasts and colours; optional 8-bit sounds; pet size from 2x to 6x
- **Moods (v0.7)**: hungry after 45 idle minutes in working hours, dozing on a turn longer than 10 minutes, sunglasses when a test command passes, lunch (12:00) and leave (17:30) reminders on weekdays with random meme lines in Vietnamese or English
- **The whip (v0.8)**: a whip button (or Shift + click) lets you hit Mochi: long lash, sparks, "WHAP!" ("CHÁT!" in Vietnamese), a running Mochi, a strike after 16 hits, and an optional real whip that tells Claude to hurry
- **Time and cost**: turn clock on the working row, tokens per session, an estimated cost (~$) and a total for today
- Reads Claude Code and Codex CLI hooks; each session carries a CC / CX tag ([docs/codex-hooks.md](docs/codex-hooks.md))
- Linux first (Linux Mint / Ubuntu on X11, and GNOME on Wayland through XWayland). Go + [Wails v3](https://v3.wails.io)

> Status: early (v0.8.1). Pet window, session panel, toasts, desktop notifications and hook intake work for Claude Code and Codex.
> Remote servers work through an SSH tunnel (see [Remote servers](#remote-servers-over-ssh)). Allow/Deny from the dock works for local and remote sessions (see [Allow / Deny](#allow--deny-from-the-dock)).

## Contents

- [Screenshots](#screenshots)
- [Install](#install)
- [Run from source](#run-from-source)
- [Local Claude Code](#local-claude-code)
- [Moods, reminders and cost](#moods-reminders-and-cost)
- [The whip](#the-whip)
- [Codex CLI](#codex-cli)
- [Allow / Deny from the dock](#allow--deny-from-the-dock)
- [Quick replies and the reply summary](#quick-replies-and-the-reply-summary)
- [GNOME on Wayland](#gnome-on-wayland)
- [Remote servers over SSH](#remote-servers-over-ssh)
- [Configuration](#configuration)
- [How it works](#how-it-works)
- [Layout](#layout)
- [Licence](#licence)

## Screenshots

All screenshots are the real UI rendered at 3x and show the whole window, so nothing is cropped.

**Mochi shows the most urgent state.**

<p align="center"><img src="docs/images/states.png" alt="Mochi: idle, working, needs you, done, error" width="100%"></p>

**Hover or click the pet for the session list** (left), with a CC (Claude Code) or CX (Codex) tag on every session and the SSH tunnels to your remote servers (Up / Connecting / Down). **Click a session** to peek at the agent's last message, click again to close (right).

<table>
<tr>
<td width="50%" valign="top"><img src="docs/images/panel.png" alt="Session panel with four sessions and two SSH tunnels" width="100%"></td>
<td width="50%" valign="top"><img src="docs/images/peek.png" alt="Session panel with the last message of a session open" width="100%"></td>
</tr>
</table>

**Allow / Deny** appears when an agent asks for permission. It shows the tool and the command, plus any options the agent suggests. **Quick replies** show the options of a question the agent asks.

<table>
<tr>
<td width="50%" valign="top"><img src="docs/images/permission.png" alt="Permission card with Allow, Deny and Always allow" width="100%"></td>
<td width="50%" valign="top"><img src="docs/images/question-card.png" alt="Question card with options and a text box" width="100%"></td>
</tr>
</table>

**A toast pops up** when a session needs you, finishes (with the first sentence of the answer) or fails. A desktop notification goes out too.

<p align="center"><img src="docs/images/toasts.png" alt="Toasts: needs your attention, finished with a summary, hit an error" width="60%"></p>

**Moods.** From left to right: hungry (nothing ran for 45 minutes in working hours, rice-bowl bubble, the sleep badge), happy right after being fed by the next prompt, dozing (a turn longer than 10 minutes, blue zzz bubble, the badge stays "working") and sunglasses (a test command passed; they stay until a test fails or the next prompt). All three themes have the same moods.

<p align="center"><img src="docs/images/moods.png" alt="Mochi hungry, fed, dozing and wearing sunglasses" width="100%"></p>

**Reminders and hunger toast.** At 12:00 and 17:30 on weekdays a toast with a meme line pops up for 15 seconds (click to dismiss), with a beep and a desktop notification; one line is drawn at random per day, never the previous one. Clicking a hungry Mochi shows a short note for 3 seconds.

<p align="center"><img src="docs/images/reminders.png" alt="Lunch reminder, leave reminder and the hungry note" width="40%"></p>

**Time and cost.** A working session counts its turn (mm:ss); the peek adds the whole session, tokens in / out, cache read / write and an estimated cost (~$ at reference API prices; Pro and Max plans are not billed per token), and the footer adds up today. Prices can be overridden in `~/.config/agentchi/prices.json`.

**Themes**: Mochi, Honey Giraffe and Jelly Cat. Each theme is a full pet plus its own UI kit and colours, and the same dock looks like this in all three. Pick one in Settings or in the tray menu. **8-bit sounds** are made with Web Audio (no sound files) for needs you, done, error, tunnel down / back and a click on the pet; choose Off / Low / Mid (default) / High in Settings, and picking a level plays a sample.

<p align="center"><img src="docs/images/themes.png" alt="The same session panel in the Mochi, Honey Giraffe and Jelly Cat themes" width="100%"></p>

**Settings** (button on the panel, left click on the tray icon, or the tray menu): language VI / EN, pet size 2x to 6x, theme (Mochi, Honey Giraffe, Jelly Cat), 8-bit sound volume (Off / Low / Mid / High), how long Mochi waits before getting hungry (Off / 30 / 45 / 60 minutes) or dozing (Off / 5 / 10 / 15 / 30), the lunch and leave reminders (on / off) and whether the estimated cost is shown, and the real whip (off by default). Reminder times (`lunch`, `leave`) and the rest are also in `~/.config/agentchi/settings.json`.

<p align="center"><img src="docs/images/settings.png" alt="Settings in English and Vietnamese" width="100%"></p>

**Tray icon** follows the state: left click shows or hides the pet, the menu has a summary, the SSH tunnel status and Quit.

<p align="center"><img src="docs/images/tray.png" alt="Tray icons: idle, working, needs you, done, error" width="80%"></p>

> The screenshots are the shipped `frontend/` with fake sessions; the tray icons are the shipped icon files (`packaging/icons`) on a mock panel. To try the same states yourself, use `scripts/fake-event.sh`.

## Install

Download the `.deb` of the latest [release](https://github.com/three-ball/agentchi/releases) (Ubuntu 24.04 / Linux Mint 22, amd64; X11 or GNOME Wayland, see [GNOME on Wayland](#gnome-on-wayland)) and install it. These commands are for **v0.8.1**:

```bash
wget https://github.com/three-ball/agentchi/releases/download/v0.8.1/agentchi_0.8.1_amd64.deb
sudo apt install ./agentchi_0.8.1_amd64.deb
agentchi                                                   # or find Agentchi in the app menu
cp /usr/share/applications/agentchi.desktop ~/.config/autostart/   # optional: start on login
```

Build the package yourself with `make deb`. `agentchi version` prints the installed version. Every command below assumes `agentchi` is on your PATH, as it is after installing the .deb; when running from source, use `make build` and put `./bin` on your PATH (or call `./bin/agentchi`).

## Run from source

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

To connect real Claude Code sessions see [docs/claude-hooks.md](docs/claude-hooks.md), for Codex CLI [docs/codex-hooks.md](docs/codex-hooks.md) (`agentchi hooks install --agent codex`, then trust the hooks once with `/hooks` in Codex).

## Local Claude Code

```bash
agentchi hooks install      # adds 9 hooks to ~/.claude/settings.json (backup kept, safe to repeat; an older Agentchi hook is updated in place)
agentchi hooks status
agentchi hooks uninstall
```

Restart Claude sessions that were already open: hooks load when a session starts. **After updating to v0.7.0 or later (v0.8.0 changed the `PostToolUse` hook for the real whip) run `hooks install` again** (and with `--ssh HOST`): it adds `PostToolUseFailure` for the sunglasses and replaces the `Stop` hook with one that also reports token usage (it needs `python3` on the machine where Claude runs; without it the hook still works, you just get no tokens). Hungry, dozing and the reminders need no hooks.

## Moods, reminders and cost

- **Hungry**: no hook event for 45 minutes (Settings: 30 / 45 / 60 / off) on a weekday between 09:00 and the leave time. Any hook event feeds Mochi. After hours and at weekends it stays asleep.
- **Sunglasses**: a `Bash` tool call whose command runs a test suite (go test, pytest, npm / pnpm / yarn / bun test, cargo test, make test, jest, vitest, mvn / gradle test, dotnet test, ...) and succeeds. A failing one (`PostToolUseFailure`) or the next prompt takes them off. The test-command list is `internal/hook`'s `IsTestCommand`.
- **Dozing**: the oldest working session has been working for 10 minutes (Settings: 5 / 10 / 15 / 30 / off). A permission request or an error interrupts and the count starts again.
- **Reminders**: lunch 12:00 and leave 17:30, Monday to Friday, once a day each; set `"lunch": "12:30"`, `"leave": "off"` and so on in `settings.json`. A reminder missed by the computer sleeping is shown if it wakes within 30 minutes, otherwise dropped. The last line used is kept in `~/.config/agentchi/reminders.json`.
- **Cost**: the Stop hook sums `message.usage` of the transcript (one count per message id, subagent sidechains skipped). The dollar figure is a reference estimate from API list prices (cache reads at 0.1x, cache writes at 1.25x input); put your own in `~/.config/agentchi/prices.json`, for example `{"opus": [5, 25]}` (input and output dollars per million tokens, matched by model-name fragment). "Today" counts what sessions spend while Agentchi runs.

## The whip

<p align="center"><img src="docs/images/whip.png" alt="Mochi hit by the whip, a x3 combo, running a lap when idle, and on strike" width="100%"></p>

Hurry Mochi up. Click the whip button on the panel header (the pointer turns into a whip), then click Mochi or a working session row; or **Shift + click** Mochi for a quick hit without picking the whip. Right click or Esc puts the whip away; a plain click still pokes.

- A hit draws a long whip lashing Mochi, sparks and "WHAP!" ("CHÁT!" in Vietnamese), and plays the whip sound twice (follows the sound setting). A working Mochi runs on the spot for 3 seconds, 3 more per hit, with a combo from x2 to x5. An idle Mochi runs one lap and looks at you. A hungry Mochi only shows the hungry bubble. Need and Error always show on top, and the whip never changes the session state, the badge, the tray or the notifications.
- A **burst** is a run of hits less than 10 seconds apart. More than 15 hits in one burst and Mochi goes **on strike** for 10 seconds (a sign over her head, and she shakes her head at more hits). This is only an animation: Claude keeps working.
- **Real whip** (Settings, off by default): without it the whip is just an effect. With it, each new burst raises *Hurry* by 1 (up to 3, back to 0 when the turn ends) for the Claude Code sessions that are working, and Agentchi sends it at the next `PostToolUse` hook as extra context: general rules (be brisk, never skip tests or safety, say so if more time is really needed) once per turn, then "Hurry N/3". A toast "Claude got Hurry N" confirms the delivery. It needs the updated hooks (`agentchi hooks install`, again with `--ssh HOST` for servers) and works for Claude Code only.

## Codex CLI

```bash
agentchi hooks install --agent codex            # merges 6 hooks into ~/.codex/hooks.json (backup kept, safe to repeat)
agentchi hooks status --agent codex
agentchi hooks uninstall --agent codex
agentchi hooks install --agent codex --ssh HOST # same on a server
```

Codex runs new hooks only after you trust them: open Codex and run `/hooks` once (again after an Agentchi update). Codex sessions show working / needs you / done with the reply summary, and Allow / Deny works too; they carry a **CX** tag next to Claude Code's **CC**. Hungry, dozing, the reminders and the turn clock work for Codex too; sunglasses and token usage need Claude Code's hooks. Codex has no `SessionEnd`, `Notification` or `StopFailure` hook, so a finished session stays Done until you quit Agentchi and there is no Error state. Details: [docs/codex-hooks.md](docs/codex-hooks.md).

## Allow / Deny from the dock

Works for Claude Code and Codex. `hooks install` also adds a `PermissionRequest` hook. While Claude Code waits for you, that hook waits for the dock:

- **Allow** and **Deny** answer the request. Extra buttons appear when Claude Code offers options, for example "Always allow Bash(npm test:*)" or "Switch mode to acceptEdits"; picking one allows this request and applies that option.
- If you do not answer within about 110 seconds, or Agentchi is not running, or the tunnel to a remote server is down, the hook prints nothing and Claude Code shows its normal prompt in the terminal. Answering in the terminal first also removes the card.
- Several requests queue up (1/2, ...). Only the dock itself can answer: the endpoint is not on the hook port, so other users of a remote server cannot approve anything through the tunnel.

Run `agentchi hooks install` (and `--ssh HOST` for servers) again after updating from an older version; it only adds what is missing. Restart Claude sessions that were already open.

## Quick replies and the reply summary

`hooks install` also adds a `PreToolUse` hook that matches only `AskUserQuestion`. When Claude asks you a question, the dock shows a card with its options; pick one (several for multi-select), or type your own text, and Claude gets that answer. "Reply in terminal" hands the question back to the terminal. Not answered in about 110 seconds, Agentchi not running or the tunnel down: Claude asks in the terminal as before.

<p align="center"><img src="docs/images/question-card.png" alt="Question card with options and a text box" width="60%"></p>

When a session finishes, the toast and notification carry the first meaningful sentence of Claude's last message, taken from the `Stop` hook (so it works over SSH too). An LLM summary is on the [roadmap](docs/ROADMAP.md).

<p align="center"><img src="docs/images/toast-summary.png" alt="Finished toast with a summary of the answer" width="60%"></p>

If a hook is missing (an older install), the session list shows an orange hint with the command to run, for this machine and for each SSH server (checked read-only every 10 minutes).

<p align="center"><img src="docs/images/hooks-hint.png" alt="Hint to run agentchi hooks install" width="60%"></p>

## GNOME on Wayland

GNOME on Wayland (the Ubuntu default) does not let an ordinary app keep its window on top, place it at a screen position or read where it is. Those only work for X11 windows, so on a Wayland session Agentchi starts GTK with its X11 backend and runs through **XWayland**, which GNOME ships by default. You do not have to do anything: it reads `XDG_SESSION_TYPE` / `WAYLAND_DISPLAY`, sets `GDK_BACKEND=x11` before GTK starts and logs one line saying so. On GNOME the window also shows on every workspace and stays out of Alt+Tab.

- `AGENTCHI_BACKEND=x11|wayland|auto` forces a choice (`wayland` runs natively, but then the window cannot stay on top or remember its place). A `GDK_BACKEND` you set yourself is left alone.
- If `DISPLAY` is empty (no XWayland), the app runs natively and says so in the log; the pet then behaves like any normal window.
- The tray icon needs the AppIndicator extension. Ubuntu enables it by default; on stock GNOME install "AppIndicator and KStatusNotifierItem Support".
- Checked on mutter 46 (Ubuntu 24.04's compositor), headless, with `E2E_WAYLAND=1 scripts/e2e-x11.sh`: stays above a raised window, flips, click-through, Allow/Deny. Not checked on a real GNOME session: dragging with a real mouse, the tray icon, several monitors with different scales, and NVIDIA drivers.

## Remote servers over SSH

Run Claude Code on a server and still see it in the pet. Agentchi owns an SSH reverse tunnel, so the server's hooks reach the app on your desktop.

```bash
agentchi hooks install --ssh my-server   # my-server: anything `ssh` accepts (alias, user@host)
```

1. The server needs `python3` and `curl`, and you must be able to `ssh my-server` without a password prompt (key or agent; `~/.ssh/config` and `ProxyJump` work).
2. The command edits `~/.claude/settings.json` on the server (other settings kept, backup `settings.json.agentchi.bak`, safe to repeat) and saves `my-server` in `~/.config/agentchi/hosts.json`.
3. Start (or restart) Agentchi. For every saved host it runs `ssh -N -R 127.0.0.1:47821:127.0.0.1:47821 my-server` and reconnects by itself when the link drops.
4. Start a **new** Claude Code session on the server. It shows up with the server's hostname.

```bash
agentchi hooks status --ssh my-server
agentchi hooks uninstall --ssh my-server
agentchi hosts list | add HOST | remove HOST   # tunnels without touching hooks
```

If port 47821 is busy on the server, set `{"ssh": "my-server", "remote_port": 47900}` in `hosts.json`, then run `hooks uninstall --ssh` and `hooks install --ssh` again. To check the tunnel, run on the server: `curl -s -X POST 127.0.0.1:47821/event -d '{}'` should answer with HTTP 204. Run only one Agentchi at a time, otherwise the second one cannot take the server port.

## Configuration

Environment variables:

| Variable | Effect |
|---|---|
| `AGENTCHI_ADDR` | listen address of the hook server (default `127.0.0.1:47821`) |
| `AGENTCHI_LANG=vi\|en` | UI language, defaults to `LANG` |
| `AGENTCHI_NOTIFY=0` | turn off desktop notifications |
| `AGENTCHI_TRAY=0` | no tray icon |
| `AGENTCHI_BACKEND=x11\|wayland\|auto` | see [GNOME on Wayland](#gnome-on-wayland) |

Files in `~/.config/agentchi/`:

| File | What |
|---|---|
| `settings.json` | language, pet size, theme, sound and the moods (`hungry`, `doze`, `lunch`, `leave`, `hide_cost`, `test_toast`, `real_whip`). Picked in Settings (button on the session panel, left click on the tray icon, or the tray menu); a saved language wins over `AGENTCHI_LANG` / `LANG` |
| `window.json` | where you left the pet |
| `hosts.json` | SSH servers whose tunnels Agentchi keeps open |
| `prices.json` | optional price overrides for the cost estimate |
| `reminders.json` | which reminders fired today and the last line used |


## How it works

```
Claude Code hook --POST /event--> 127.0.0.1:47821 --> state.Store --> /api/state --> pet (HTML/CSS/JS)
```

The pet always shows the most urgent session: need > error > working > done > sleep.

```
PermissionRequest hook --POST /permission (blocks)--> dock card --Allow/Deny--> JSON on the hook's stdout --> Claude Code
```

### How the whip works

```
whip click --POST /api/whip--> internal/whip (burst, combo, strike, Hurry) --> pet plays the answer
PostToolUse hook --POST /event--> reply {"hookSpecificOutput":{"additionalContext":"... Hurry N/3"}} --> Claude Code
```

## Layout

| Path | What |
|---|---|
| `main.go` | Wails window and local servers |
| `internal/state` | session store and priority, token usage and cost estimate |
| `internal/mood` | lunch / leave reminders: schedule and meme lines |
| `internal/hook` | Claude Code hook payload to event |
| `internal/server` | `/event`, `/permission`, `/api/state`, `/api/window`, `/api/whip` |
| `internal/whip` | whip bursts, combo, strike and the real whip's Hurry level |
| `internal/perm` | pending Allow/Deny requests and questions, and the hook's answer |
| `internal/summary` | first sentence of Claude's last message, for the toast and notification |
| `internal/notify` | desktop notifications via `notify-send` |
| `internal/config` | saved window position, remote host list |
| `internal/tunnel` | supervised SSH reverse tunnels |
| `internal/install` | hook installer, local and over SSH |
| `frontend/` | pet UI, themes (`assets/themes/<name>`: pet sprites and UI kit), 8-bit sounds, font |
| `docs/` | design rules, roadmap, hook setup |

## Licence

Code: MIT. Pet art and UI kit of all three themes (v0.7 moods art and v0.8 whip art included) (Mochi, Honey Giraffe, Jelly Cat; `frontend/assets/themes/*`): CC0. Font Mochi Grid: SIL OFL 1.1. See [LICENSE](LICENSE).
