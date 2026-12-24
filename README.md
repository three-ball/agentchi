# Agentchi

Too lazy to alt+tab every minute just to check whether Claude has finished? Agentchi puts a tiny pixel pet on your desktop that does the checking for you. Mochi sleeps while nothing runs, works while Claude works, jumps when it needs you and cheers when it is done. Glance at it, or let it ping you, and get back to what you were doing.

<p align="center"><img src="docs/images/demo.gif" alt="Mochi goes from sleeping to working, asks for you, then celebrates; the session list opens on hover" width="480"></p>

## What it does

- **Shows the state of your agents**: idle, working, needs you, done, error, for Claude Code and Codex CLI, local and over SSH. Hover the pet for the session list; a toast and a desktop notification tell you when a session needs you or finishes, with the first sentence of the answer.
- **Allow / Deny and answers from the dock**: permission requests and `AskUserQuestion` cards are answered with one click, no terminal needed.
- **Moods**: hungry when nothing runs for a while, dozing on a long turn, sunglasses when your tests pass, lunch and leave reminders.
- **Reactions (v0.10)**: Mochi holds the prop of what Claude is doing (book, keyboard, hammer, magnifier), shoots confetti when Claude commits or pushes, puts on pyjamas after 23:00, sweats when your RAM or CPU is nearly full and names the program, and repeats a note you left on a session when it finishes. See [Reactions and alerts](#reactions-and-alerts).
- **Care (v0.9)**: Mochi lies down when you are out of quota, shows a battery when it is low, holds her belly while Claude compacts and burps after, pops a tiny Mochi for every subagent, and reminds you to stretch and drink water.
- **Jump to the session**: the **Open** button on a session row (or a click on its toast) opens that session in Claude Desktop, or raises the terminal or editor whose title shows its folder, see [Jump to a session's window](#jump-to-a-sessions-window).
- **Update alert and start on login**: the running version and a **Check for updates** button in Settings and the tray menu, a toast when GitHub has a newer release (click to open its page), and a *Start on login* switch in Settings.
- **The whip**: click the whip button to hurry Mochi up (and, optionally, Claude).
- **Time and cost**: turn clock, tokens per session, an estimated cost and a total for today.
- **Themes and sounds**: Mochi, Honey Giraffe, Jelly Cat; optional 8-bit sounds; pet size 2x to 6x; a power button to quit with a goodbye animation.
- Always on top, transparent, draggable, with a tray icon. Runs on Windows 11 (see [Windows](#windows)) and Linux (Linux Mint / Ubuntu on X11, GNOME, Sway and Hyprland on Wayland through XWayland, Arch Linux from the PKGBUILDs in `packaging/arch`). Go + [Wails v3](https://v3.wails.io).

> Status: early (v0.11.0). Remote servers work through an SSH tunnel (see [Remote servers](#remote-servers-over-ssh)).

## Contents

- [Screenshots](#screenshots)
- [Install](#install)
- [Windows](#windows)
- [Run from source](#run-from-source)
- [Local Claude Code](#local-claude-code)
- [Moods, reminders and cost](#moods-reminders-and-cost)
- [Care](#care)
- [Reactions and alerts](#reactions-and-alerts)
- [Jump to a session's window](#jump-to-a-sessions-window)
- [Updates and start on login](#updates-and-start-on-login)
- [The whip](#the-whip)
- [Codex CLI](#codex-cli)
- [Allow / Deny from the dock](#allow--deny-from-the-dock)
- [Quick replies and the reply summary](#quick-replies-and-the-reply-summary)
- [GNOME on Wayland](#gnome-on-wayland)
- [Arch Linux, Hyprland and Sway](#arch-linux-hyprland-and-sway)
- [Remote servers over SSH](#remote-servers-over-ssh)
- [Reporting a display glitch](#reporting-a-display-glitch)
- [Configuration](#configuration)
- [How it works](#how-it-works)
- [Layout](#layout)
- [Licence](#licence)

## Screenshots

All screenshots are the real UI rendered at 3x and show the whole window, so nothing is cropped.

**Mochi shows the most urgent state.**

<p align="center"><img src="docs/images/states.png" alt="Mochi: idle, working, needs you, done, error" width="100%"></p>

**Hover or click the pet for the session list** (left), with a CC (Claude Code) or CX (Codex) tag on every session and the SSH tunnels to your remote servers (Up / Connecting / Down). **Open** on a row jumps to that session ([details](#jump-to-a-sessions-window)). **Click a session** to peek at the agent's last message, click again to close (right).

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

**Care (v0.9).** Left to right, top to bottom: full belly while Claude compacts, the burp after it, tiny Mochis for running subagents (three show, then "+N"), out of quota (flat, with the time it comes back) and the low-quota battery with its toast.

<p align="center"><img src="docs/images/care.png" alt="Mochi full, burping, with tiny subagent Mochis, out of quota and with a low battery" width="100%"></p>

**Reminders and hunger toast.** At 12:00 and 17:30 on weekdays a toast with a meme line pops up for 15 seconds (click to dismiss), with a beep and a desktop notification; one line is drawn at random per day, never the previous one. Clicking a hungry Mochi shows a short note for 3 seconds.

<p align="center"><img src="docs/images/reminders.png" alt="Lunch reminder, leave reminder and the hungry note" width="40%"></p>

**Time and cost.** A working session counts its turn (mm:ss); the peek adds the whole session, tokens in / out, cache read / write and an estimated cost (~$ at reference API prices; Pro and Max plans are not billed per token), and the footer adds up today. Prices can be overridden in `~/.config/agentchi/prices.json`.

**Themes**: Mochi, Honey Giraffe and Jelly Cat. Each theme is a full pet plus its own UI kit and colours, and the same dock looks like this in all three. Pick one in Settings or in the tray menu. **8-bit sounds** are made with Web Audio (no sound files) for needs you, done, error, tunnel down / back and a click on the pet; choose Off / Low / Mid (default) / High in Settings, and picking a level plays a sample.

<p align="center"><img src="docs/images/themes.png" alt="The same session panel in the Mochi, Honey Giraffe and Jelly Cat themes" width="100%"></p>

**Settings** (button on the panel, left click on the tray icon, or the tray menu; it scrolls inside the panel): the running version with **Check for updates**, language VI / EN, pet size 2x to 6x, theme, 8-bit sound volume, hungry and doze delays, lunch and leave reminders (with `-` / `+` to change the time and on / off), whether the cost is shown, the low-quota level, the stretch and water reminders, the real whip (off by default), the night owl hour and overload threshold, update alerts, start on login and debug logging (off by default, see [Reporting a display glitch](#reporting-a-display-glitch)). The power button next to Settings in the panel header quits: Mochi waves, dissolves, and the app quits (click Mochi during the animation to cancel). Everything is also in `~/.config/agentchi/settings.json`.

<p align="center"><img src="docs/images/settings.png" alt="Settings" width="100%"></p>

**Tray icon** follows the state: left click shows or hides the pet, the menu has a summary, the SSH tunnel status, the version with *Check for updates*, and Quit.

<p align="center"><img src="docs/images/tray.png" alt="Tray icons: idle, working, needs you, done, error" width="80%"></p>

> The screenshots are the shipped `frontend/` with fake sessions; the tray icons are the shipped icon files (`packaging/icons`) on a mock panel. To try the same states yourself, use `scripts/fake-event.sh`.

## Install

**With apt (recommended)**, Ubuntu 24.04 / Linux Mint 22, amd64. Add the repository once:

```bash
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://three-ball.github.io/agentchi/agentchi.gpg | sudo tee /etc/apt/keyrings/agentchi.gpg >/dev/null
echo "deb [arch=amd64 signed-by=/etc/apt/keyrings/agentchi.gpg] https://three-ball.github.io/agentchi stable main" | sudo tee /etc/apt/sources.list.d/agentchi.list
sudo apt update && sudo apt install agentchi
```

New versions then arrive with `sudo apt update && sudo apt upgrade`, or in Mint's Update Manager.

**Or install a single .deb.** Download the `.deb` of the latest [release](https://github.com/three-ball/agentchi/releases) (Ubuntu 24.04 / Linux Mint 22, amd64; X11 or GNOME Wayland, see [GNOME on Wayland](#gnome-on-wayland)) and install it. These commands are for **v0.11.0**:

```bash
wget https://github.com/three-ball/agentchi/releases/download/v0.11.0/agentchi_0.11.0_amd64.deb
sudo apt install ./agentchi_0.11.0_amd64.deb
agentchi                                                   # or find Agentchi in the app menu
```

To start Agentchi when you log in, switch on **Start on login** in Settings (it writes `~/.config/autostart/agentchi.desktop`; switching it off deletes the file).

On **Arch Linux** and derivatives build the PKGBUILD instead (see [Arch Linux, Hyprland and Sway](#arch-linux-hyprland-and-sway)). Build the .deb yourself with `make deb`. `agentchi version` prints the installed version. Every command below assumes `agentchi` is on your PATH, as it is after installing the .deb; when running from source, use `make build` and put `./bin` on your PATH (or call `./bin/agentchi`).

## Windows

Windows 11, 64-bit. Download `agentchi-0.11.0-windows-amd64-setup.exe` from the latest [release](https://github.com/three-ball/agentchi/releases) and run it. It installs for your user only, with no admin rights, and offers to add the Claude hooks. There is also a `.zip` if you prefer not to install.

The files are **not code signed**, so Windows SmartScreen asks once: **More info, Run anyway**. **Smart App Control**, on some freshly installed PCs, blocks every unsigned program; there is no per-app exception.

```powershell
cd "$env:LOCALAPPDATA\Programs\Agentchi"
.\agentchi.exe hooks install                  # Claude desktop app and CLI
.\agentchi.exe hooks install --agent codex    # Codex; then run /hooks in Codex and trust them
```

Settings and notes are in `%APPDATA%\agentchi`. Mochi shows her own bubbles only; `AGENTCHI_NOTIFY=1` adds Windows toasts. Not on Windows yet: the status line quota, the overload alert and WSL. Details and troubleshooting: [docs/windows.md](docs/windows.md).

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
agentchi hooks install      # adds 14 hooks to ~/.claude/settings.json (backup kept, safe to repeat; an older Agentchi hook is updated in place)
agentchi hooks status
agentchi hooks uninstall
agentchi hooks install --statusline   # optional: also reports your quota (see Care)
```

Restart Claude sessions that were already open: hooks load when a session starts. **After updating run `hooks install` again** (and with `--ssh HOST`). v0.10 adds no hook: the props, confetti and notes use the `PostToolUse` / `PostToolUseFailure` hooks you already have, so after updating from v0.9 nothing needs reinstalling (older hooks than v0.9 do). v0.9 adds `StopFailure`, `PreCompact`, `PostCompact`, `SubagentStart` and `SubagentStop`; earlier versions added `PostToolUseFailure` for the sunglasses, changed `PostToolUse` for the real whip and replaced the `Stop` hook with one that also reports token usage (it needs `python3` on the machine where Claude runs; without it the hook still works, you just get no tokens). Hungry, dozing and the reminders need no hooks.

## Moods, reminders and cost

- **Hungry**: no hook event for 45 minutes (Settings: 30 / 45 / 60 / off) on a weekday between 09:00 and the leave time. Any hook event feeds Mochi. After hours and at weekends it stays asleep.
- **Sunglasses**: a `Bash` tool call whose command runs a test suite (go test, pytest, npm / pnpm / yarn / bun test, cargo test, make test, jest, vitest, mvn / gradle test, dotnet test, ...) and succeeds. A failing one (`PostToolUseFailure`) or the next prompt takes them off. The test-command list is `internal/hook`'s `IsTestCommand`.
- **Dozing**: the oldest working session has been working for 10 minutes (Settings: 5 / 10 / 15 / 30 / off). A permission request or an error interrupts and the count starts again. A prop (see [Reactions and alerts](#reactions-and-alerts)) or the night pyjamas show instead of the doze pose while a tool is running.
- **Reminders**: lunch 12:00 and leave 17:30, Monday to Friday, once a day each; set `"lunch": "12:30"`, `"leave": "off"` and so on in `settings.json`. A reminder missed by the computer sleeping is shown if it wakes within 30 minutes, otherwise dropped. The last line used is kept in `~/.config/agentchi/reminders.json`.
- **Cost**: the Stop hook sums `message.usage` of the transcript (one count per message id, subagent sidechains skipped). The dollar figure is a reference estimate from API list prices (cache reads at 0.1x, cache writes at 1.25x input); put your own in `~/.config/agentchi/prices.json`, for example `{"opus": [5, 25]}` (input and output dollars per million tokens, matched by model-name fragment). "Today" counts what sessions spend while Agentchi runs.

## Care

New in v0.9, with art for all three themes. These need the v0.9 hooks (`agentchi hooks install`, again with `--ssh HOST` for servers).

- **Out of quota**: a turn that ends on a rate limit (`StopFailure` with `error: rate_limit`) lays Mochi flat, shows the error badge and a toast "Out of quota, resting". When the quota data is known, the time it comes back is drawn over the pet and Mochi gets up by herself then.
- **Low quota**: below 25% left (Settings: off / 10 / 25 / 50) a battery bubble shows and one toast per window warns "25% quota left, Resets 16:30". The numbers only reach hooks through Claude Code's status line, so run `agentchi hooks install --statusline` (it wraps your current status line command and keeps it working; `hooks uninstall` restores it). Claude.ai Pro / Max only, CLI only.
- **Full belly**: between `PreCompact` and `PostCompact` Mochi holds her belly, then burps once with a toast "Claude just forgot a bit / Repeat the key points".
- **Tiny Mochis**: every running subagent pops up as a half-size Mochi beside the pet, works, waves and pops away when done (or when the turn ends). Three show, then "+N".
- **Stretch and water**: after 90 minutes of continuous work (Settings: off / 45 / 60 / 90 / 120) Mochi stretches and a toast says "Time to stretch!"; a drink-water reminder comes every 60 minutes (Settings: off / 30 / 45 / 60 / 90). "Continuous" means no gap of 10 minutes without hook events.

## Reactions and alerts

New in v0.10, with art for all three themes. They use the hooks from v0.9 (nothing new to install) and each one is a Settings choice or has no cost when unused.

<p align="center"><img src="docs/images/reactions.png" alt="Mochi reading, typing, hammering, searching the web, shooting confetti, in pyjamas working and sleeping, and with the heat bubble" width="100%"></p>

- **Props by task**: while a session works, Mochi holds what Claude is doing: reading or searching code (`Read`, `Grep`, `Glob`) a book and round glasses, editing (`Edit`, `Write`) a keyboard, shell commands (`Bash`) a hammer, the web (`WebSearch`, `WebFetch`) a magnifier; any other tool keeps the normal working pose. Claude's hooks only report a tool when it ends, so the pose is the tool that just finished; it goes back to the normal pose after 30 seconds without one, and each pose is held 1.5 seconds so quick changes do not flicker. A prop beats dozing, and a permission request or an error always wins. Codex tools map the same way.
- **Confetti**: a `git commit` or `git push` in a shell command that went through (a failed one is `PostToolUseFailure`; for Codex the output must not show `error:`, `fatal:` or `[rejected]`; `--dry-run` does not count) makes Mochi fire a party popper, with a cheer and a toast "Pushed, party time!".
- **Night owl**: from 23:00 to 05:00 (Settings: off / 22 / 23 / 0) Mochi wears pyjamas instead of the props, and sleeps hugging a pillow when nothing runs. While you are still working she yawns once with the toast "It's late, go to bed", and again every hour.
- **Session notes**: click a session row to open it, type a note (up to 52 characters) in the *Note* box and press Enter; a small paper icon marks the row. When that session finishes, the note comes back once as a toast and in the desktop notification, for example "test on Mint". It is kept in `~/.config/agentchi/notes.json` (a session that ends first drops its note). Notes are written only from the dock window, never through the hook port.
- **Overload alert**: every 5 seconds Agentchi reads `/proc` of **the machine it runs on**. RAM in use above the threshold for 15 seconds, or CPU for 30 seconds (Settings: off / 80 / 90 / 95 percent, default 90), makes Mochi sweat for a few seconds, with a toast and a desktop notification such as "RAM at 92%, chrome · 6.1 GB" naming the program that uses the most (all its processes added up). Then the heat bubble stays until the load is 5 points under the threshold. A new alert is announced at most every 10 minutes. SSH servers are not watched.

<p align="center"><img src="docs/images/notes.png" alt="A note typed on a session row, and the toast that repeats it when the session finishes" width="100%"></p>

<p align="center"><img src="docs/images/settings-reactions.png" alt="Settings: night owl hour and overload threshold" width="60%"></p>

## Jump to a session's window

Every row of the session list has an **Open** button, and a click on a "needs you", "done" or error toast does the same: Agentchi asks the window manager to raise a window and tells you when it finds none.

- A session of the **Claude Desktop** Code tab, local or over SSH, opens **that very session** in the app. Agentchi finds the app's record of it in `~/.config/Claude/claude-code-sessions` and follows the app's `claude://code/continue` link. Neither is a documented interface, so after a Claude Desktop update Open may only raise the app.
- Otherwise a terminal or editor (gnome-terminal, kitty, Alacritty, WezTerm, Konsole, VS Code, JetBrains, ...) whose **title contains the session's folder name** wins, because that is very likely the session itself. Most terminals put the folder in the title.
- Otherwise **Claude Desktop** is raised as it is (Claude sessions only).
- On **Windows** Open works the same way: the chat in Claude Desktop, else a terminal or editor window that names the folder, else Claude Desktop. Rows of Claude Desktop sessions are named after the chat title.
- On Linux it works on **X11** (Linux Mint Cinnamon, Xfce, KDE, GNOME on Xorg) and for XWayland windows on Wayland. A native Wayland window (a terminal or Electron app running without XWayland) cannot be listed or raised by another app, so nothing is found. Sessions on SSH servers are matched by the same folder name in your local terminal's title.

## Updates and start on login

About 20 seconds after it starts, and then twice a day, Agentchi asks the GitHub API for the latest release of this project. When it is newer than the installed version, Mochi shows a toast once per version and the session panel keeps a row "New version X"; a click opens the release page in your browser. Nothing is downloaded or installed for you: with the apt repository (see [Install](#install)) run `sudo apt update && sudo apt upgrade`, otherwise download the `.deb` and install it; on Windows, run the new setup. Switch **Update alerts** off in Settings (or set `AGENTCHI_UPDATE_CHECK=0`) and it never connects to GitHub. Development builds (`agentchi version` prints `dev`) never check.

**Which version am I on?** The first row of Settings (and the tray menu) shows it, with **Check for updates**: it asks GitHub right away and says *Up to date* or offers the newer version. The button works even with Update alerts off; `AGENTCHI_UPDATE_CHECK=0` removes it. When the apt repository is set up, the panel row for a new version also shows the `apt` command to upgrade.

**Start on login** in Settings creates or removes the autostart entry for the current user. It follows the desktop's own switch too: if Cinnamon, GNOME or KDE turned the entry off, Settings shows Off.

## The whip

<p align="center"><img src="docs/images/whip.png" alt="Mochi hit by the whip, a x3 combo, running a lap when idle, and on strike" width="100%"></p>

Hurry Mochi up. Click the whip button on the panel header (the pointer turns into a whip), then click Mochi or a working session row; or **Shift + click** Mochi for a quick hit without picking the whip. Right click or Esc puts the whip away; a plain click still pokes.

- A hit draws a long whip lashing Mochi, sparks and "WHAP!" ("CHÁT!" in Vietnamese), and plays the whip sound twice (follows the sound setting). A working Mochi runs on the spot for 3 seconds, 3 more per hit, with a combo from x2 to x5. An idle Mochi runs one lap and looks at you. A hungry Mochi only shows the hungry bubble. Need and Error always show on top, and the whip never changes the session state, the badge, the tray or the notifications.
- A **burst** is a run of hits less than 10 seconds apart. More than 15 hits in one burst and Mochi goes **on strike** for 10 seconds (a sign over her head, and she shakes her head at more hits). This is only an animation: Claude keeps working.
- **Real whip** (Settings, off by default): without it the whip is just an effect. With it, each new burst raises *Hurry* by 1 (up to 3, back to 0 when the turn ends) for the Claude Code sessions that are working, and Agentchi sends it at the next `PostToolUse` hook as extra context: general rules (be brisk, never skip tests or safety, say so if more time is really needed) once per turn, then "Hurry N/3". A toast "Claude got Hurry N" confirms the delivery. It needs the updated hooks (`agentchi hooks install`, again with `--ssh HOST` for servers) and works for Claude Code only.

## Codex CLI

On Windows use the commands under [Windows](#windows); the SSH options below are for Linux servers.

```bash
agentchi hooks install --agent codex            # merges 6 hooks into ~/.codex/hooks.json (backup kept, safe to repeat)
agentchi hooks status --agent codex
agentchi hooks uninstall --agent codex
agentchi hooks install --agent codex --ssh HOST # same on a server
```

Codex runs new hooks only after you trust them: open Codex and run `/hooks` once (again after an Agentchi update). **Upgrading from 0.10.3 or older:** run `agentchi hooks install --agent codex` again (add `--ssh HOST` for servers), then trust the hooks with `/hooks`; this adds the `Interrupt` and `SessionEnd` hooks and the check that hides helper sessions. Codex sessions show working / needs you / done with the reply summary, and Allow / Deny works too; they carry a **CX** tag next to Claude Code's **CC**. Hungry, dozing, the reminders and the turn clock work for Codex too; sunglasses (read from the command output) and token usage (read from the session's rollout) work as well. Codex has no `Notification` or `StopFailure` hook, so there is no Error state; helper sessions of "Approve for me" are not listed. Details: [docs/codex-hooks.md](docs/codex-hooks.md).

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

## Arch Linux, Hyprland and Sway

**Install.** The packages are **not on the AUR yet**, so `yay -S agentchi-bin` does not work for now. Build them from the PKGBUILDs in the repo: `agentchi-bin` unpacks the binary from the release `.deb` (nothing to compile), `agentchi` builds the release tag from source (needs `go`). Both depend on `gtk3` and `webkit2gtk-4.1`.

```bash
git clone https://github.com/three-ball/agentchi && cd agentchi/packaging/arch/agentchi-bin
makepkg -si                    # installs agentchi from the v0.11.0 .deb
```

The packages are untested on a real Arch system so far (only `makepkg`'s download, checksum and file layout were checked in an Arch container); please report problems as issues. For `agentchi` (source build) run `updpkgsums` first, its checksum is `SKIP`.

Optional: `libnotify` (desktop notifications), `python` (token totals in the Stop hook), `openssh` (remote servers), `xorg-xwayland` (see below). Autostart: `exec-once = agentchi` in `hyprland.conf`, or `exec agentchi` in the Sway config. Start it from the compositor, not from a systemd user unit, so that `DISPLAY` is set; without it Agentchi falls back to native Wayland and cannot stay on top or remember its position.

**Why XWayland.** Hyprland, Sway and the other wlroots compositors have no "always on top" or "place my window here" for ordinary Wayland apps, so Agentchi runs through XWayland there, as it does on GNOME ([details](#gnome-on-wayland)). Install `xorg-xwayland` (Hyprland depends on it; on Sway it is optional). A tiling compositor would put the window in a tile, so tell it that the pet floats:

```ini
# Hyprland, hyprland.conf (0.53 and later)
windowrule = match:class ^[Aa]gentchi$, float on, pin on, no_initial_focus on, border_size 0, no_shadow on, no_blur on, no_anim on
```

```lua
-- Hyprland with the Lua config
hl.window_rule({
  name  = "agentchi",
  match = { class = "^[Aa]gentchi$" },
  float = true, pin = true, no_initial_focus = true,
  border_size = 0, no_shadow = true, no_blur = true, no_anim = true,
})
```

```
# Sway, ~/.config/sway/config
for_window [class="^Agentchi$"] floating enable, sticky enable, border none
no_focus [class="^Agentchi$"]
```

`pin` / `sticky` show the pet on every workspace; leave them out to keep it on one. A fullscreen window covers the pet, as it covers everything else.

**Sway.** Sway ignores a floating X11 window's own request to move, so Agentchi asks Sway directly (`swaymsg '[class="Agentchi"] move absolute position X Y'`, used whenever `SWAYSOCK` is set). `swaymsg` ships with Sway.

**Tray.** The tray icon is a StatusNotifierItem. Waybar (`tray` module), KDE, and any bar with an SNI host show it; bars without one (a bare `i3bar`, `eww` without a tray widget) do not, and then `AGENTCHI_TRAY=0` hides the attempt.

**What was checked.** On Ubuntu 24.04's Sway 1.9 and Xwayland 23.2, headless: the pet floats above a tiled terminal, opens at the saved position, grows the panel around the pet, and registers in Waybar's tray. Not checked on real hardware: Hyprland (the rule syntax is from its wiki; XWayland windows can move themselves there), dragging with a real mouse on Sway, mixed-DPI monitors, and the packages installed on a real Arch system.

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

## Reporting a display glitch

If something looks wrong (for example a piece of the panel stays on screen above Mochi):

1. Turn on **Debug logging** in Settings (it is off by default) and keep using the app until the glitch shows again. The app then writes `~/.local/state/agentchi/debug.log`: window sizes and positions, session state changes (a short hash instead of the session id), settings changes and a window line each minute. It never holds messages, prompts or project names, it is readable by you only, and it is cut back to its newest half past 1 MB. `AGENTCHI_DEBUG=1 agentchi` turns it on for one run.
2. Leave the glitch on screen and run `agentchi diagnose`. It prints the version, the desktop and session type (X11 or Wayland), the window manager, the GTK and WebKit versions, the window as the X server sees it, the window as the app sees it and the latest window events. It has no messages, prompts, project names or tokens.
3. Send the output and `debug.log` with a screenshot, and say whether the glitch goes away when you move the mouse over it or reopen the panel.

<p align="center"><img src="docs/images/settings-debug.png" alt="The Debug logging switch at the end of Settings" width="60%"></p>

Turn Debug logging off again when you are done.

On Windows the report is `& "$env:LOCALAPPDATA\Programs\Agentchi\agentchi.exe" diagnose`; it includes the page scale.

## Configuration

Environment variables:

| Variable | Effect |
|---|---|
| `AGENTCHI_ADDR` | listen address of the hook server (default `127.0.0.1:47821`) |
| `AGENTCHI_LANG=vi\|en` | UI language, defaults to `LANG` |
| `AGENTCHI_NOTIFY=0` | turn off desktop notifications (Windows: off by default, `1` turns toasts on) |
| `AGENTCHI_TRAY=0` | no tray icon |
| `AGENTCHI_UPDATE_CHECK=0` | never ask GitHub for a newer release |
| `AGENTCHI_BACKEND=x11\|wayland\|auto` | see [GNOME on Wayland](#gnome-on-wayland) |

Files in `~/.config/agentchi/` (`%APPDATA%\agentchi` on Windows):

| File | What |
|---|---|
| `settings.json` | language, pet size, theme, sound and the moods (`hungry`, `doze`, `lunch`, `leave`, `hide_cost`, `test_toast`, `real_whip`, `no_update_check`, `low_quota`, `break`, `water`, `overload`, `night`). Picked in Settings (button on the session panel, left click on the tray icon, or the tray menu); a saved language wins over `AGENTCHI_LANG` / `LANG` |
| `window.json` | where you left the pet |
| `hosts.json` | SSH servers whose tunnels Agentchi keeps open |
| `prices.json` | optional price overrides for the cost estimate |
| `reminders.json` | which reminders fired today and the last line used |
| `notes.json` | the notes you left on sessions, until they finish |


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
| `internal/sysload` | RAM and CPU of this machine from `/proc`, and the program using the most |
| `internal/focus` | raises a session's window (Claude Desktop or its terminal) through the X11 window manager |
| `internal/update` | asks GitHub for a newer release |
| `internal/diag` | the window event log and the `agentchi diagnose` report |
| `internal/autostart` | the *Start on login* entry in `~/.config/autostart` |
| `internal/proc` | starting programs and opening links, per OS |
| `cmd/agentchi-hook` | the hook relay Codex runs on Windows |
| `internal/wm` | moves the window through `swaymsg` on Sway |
| `internal/notify` | desktop notifications via `notify-send` |
| `internal/config` | saved window position, remote host list |
| `internal/tunnel` | supervised SSH reverse tunnels |
| `internal/install` | hook installer, local and over SSH |
| `frontend/` | pet UI, themes (`assets/themes/<name>`: pet sprites and UI kit), 8-bit sounds, font |
| `docs/` | design rules, roadmap, hook setup |

## Licence

Code: MIT. Pet art and UI kit of all three themes, including the moods, whip, care and reaction art (Mochi, Honey Giraffe, Jelly Cat; `frontend/assets/themes/*`): CC0. Font Mochi Grid: SIL OFL 1.1. See [LICENSE](LICENSE).
