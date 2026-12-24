# Changelog

## 0.11.0 (2026-12-25)

Agentchi for Windows 11. The Linux app is unchanged apart from the version.

- **Windows app**: the same Mochi, panel and cards, with click-through around the pet. A per-user installer (no admin rights) and a zip; both are **not code signed**, see [docs/windows.md](docs/windows.md)
- **Claude** (desktop app and CLI) connects through `type: "http"` hooks; **Codex** through a small `agentchi-hook.exe` relay. `agentchi hooks install` writes either
- **Open** lands on the very chat in Claude Desktop, and session rows are named after the chat title
- Mochi's own bubbles only: no Windows toasts unless `AGENTCHI_NOTIFY=1`
- **Start on login**, window sizes that follow display scale and text size, `agentchi diagnose` with the scale factor, `hook.log` for Codex hooks
- Not on Windows yet: the status line quota, the overload alert, WSL. Uninstalling has not been tested

## 0.10.4 (2026-12-24)

- **Codex: no more phantom sessions.** Codex's "Approve for me" mode starts a helper session (the guardian) for each approval; it never sends `Stop`, so each one stayed in the panel as Working. Helper sessions (a rollout whose source is a subagent, read from `transcript_path`) are now skipped by the hook itself, so it also works on SSH servers. Also: Esc (`Interrupt`) ends the turn, `SessionEnd` removes the session, and a Codex session that is Working but silent for 30 minutes is shown as Idle. Run `agentchi hooks install --agent codex` again (and `/hooks` in Codex) to get the two new hooks and the helper check

## 0.10.3 (2026-12-23)

A way to collect what is needed to fix a display glitch, and a trial fix for one.

- **`agentchi diagnose`**: prints a report to attach to a bug: version, desktop and session type, GTK and WebKit versions, window manager, window size and position, and the latest window events. It holds no messages, prompts, project names or tokens
- **Debug logging** (Settings, off by default; `AGENTCHI_DEBUG=1` also turns it on): writes `~/.local/state/agentchi/debug.log` (readable by you only, cut back to its newest half past 1 MB) with window sizes and positions, session state changes, settings changes and a window line each minute. It never holds messages, prompts, project names or session ids (sessions show as a short hash)
- **Attempted fix, not confirmed**, for a piece of the closed panel that sometimes stays on screen above Mochi: the window is now repainted right after it shrinks or moves. The glitch could not be reproduced on a test X server, so it may not be gone; if it still shows, turn on Debug logging and send the log with `agentchi diagnose`. `AGENTCHI_REPAINT=0` switches the repaint off to compare

## 0.10.2 (2026-12-22)

See which version you run, and check for a new one.

- **Version on screen**: the running version is the first row of Settings and a line of the tray menu
- **Check for updates** button (Settings and tray): asks GitHub now and says up to date, or offers the newer version
- The new-version row in the panel shows which version you run, and the `apt` upgrade command when the apt repository is set up

## 0.10.1 (2026-12-22)

Fix for the **Open** button with Claude Desktop, tested on Linux Mint.

- **Fix**: **Open** did not find Claude Desktop, whose window class on Linux is `com.anthropic.Claude`
- **Open goes to the session**: for a session Claude Desktop knows (local or SSH), Open shows that very session through `claude://code/continue`, an undocumented link of the app; other sessions still get their window raised

## 0.10.0 (2026-12-22)

For Linux Mint / Ubuntu: jump to the window, update alerts, start on login, and Mochi's new reactions and alerts. Tested on Linux Mint.

- **Jump to the window**: an **Open** button on every session row, and a click on a needs-you / done / error toast, raise the window of the session through the X11 window manager (`_NET_ACTIVE_WINDOW`, pure Go, no `xdotool` needed): a terminal or editor whose title contains the session's folder, otherwise Claude Desktop. Claude Desktop is raised as an app, not opened at the session. Native Wayland windows cannot be reached; a toast says so when nothing is found
- **Update alert**: asks the GitHub API for the latest release shortly after start and twice a day, shows one toast per new version and a row in the panel, and a click opens the release page (only this project's release pages are ever opened). Settings has an **Update alerts** switch; `AGENTCHI_UPDATE_CHECK=0` also turns it off
- **Start on login** in Settings, replacing the manual `cp` of the .desktop file
- The new `/ui/extras`, `/ui/jump`, `/ui/autostart` and `/ui/update/open` calls exist only in the dock window, never on the hook port that SSH tunnels reach

### Reactions and alerts

Art from the design team's `agentchi_v010.zip` for Mochi, Honey and Jelly (CC0): nine pet strips each (`pet_work_read/edit/bash/web`, `pet_confetti`, `pet_night_work/sleep/yawn`, `pet_sweat`) and three shared UI files in `themes/mochi/ui` (`fx_confetti`, `bubble_heat`, `icon_note`), with the updated `tags.json` of each theme. The Aseprite sources are not committed. The Taro theme that came in the same zip is on hold for copyright reasons and is not part of this branch.

- **Props by task**: the pet changes pose with the last tool Claude finished: reading or searching code (`Read`, `Grep`, `Glob`) the book, editing (`Edit`, `Write`) the keyboard, shell commands (`Bash`) the hammer, the web (`WebSearch`, `WebFetch`) the magnifier. Only `PostToolUse` and `PostToolUseFailure` carry the tool, so the pose is the tool that just ended and goes back to `working` after 30 s without one. A pose is held 1.5 s so quick changes do not flicker. A known tool beats dozing. Needs-you and error always win. Codex tools map the same way (`apply_patch`, shell). No new hooks to install
- **Confetti on commit or push**: a `git commit` or `git push` in a Bash command that went through (Claude: `PostToolUse`, a failed one is `PostToolUseFailure`; Codex: the output must not show `error:`, `fatal:` or `[rejected]`) plays the confetti pose and paper layer once, a cheer and a toast. `--dry-run` does not count
- **Night owl**: from 23:00 (Settings: off, 22, 23, 0) to 05:00 Mochi wears pyjamas instead of the props and sleeps hugging a pillow when idle. While you are still working she yawns once and shows "It's late, go to bed", again every hour
- **Session notes**: open a session row and type a note (52 characters, Enter saves, a paper icon marks the row). When that session finishes, the note comes back as a toast and in the desktop notification, once. Kept in `~/.config/agentchi/notes.json`; written only from the dock window (`POST /ui/note`), never on the hook port
- **Overload alert**: every 5 s Agentchi reads `/proc` of the machine it runs on. RAM used above the threshold for 15 s, or CPU for 30 s (Settings: off, 80, 90, 95 percent, default 90), makes Mochi sweat for 4 s with a toast and a desktop notification naming the program that uses the most (all its processes added up), then the heat bubble stays until the load is 5 points under the threshold. A new alert is announced at most every 10 minutes. It watches only this machine, not the SSH hosts. `AGENTCHI_PROC_ROOT` points it at a fake `/proc` for tests

## 0.9.1 (2026-12-21)

Arch Linux support and a Sway fix. No UI change, so the screenshots stay.

- **Arch Linux**: PKGBUILDs (not on the AUR yet) `agentchi-bin` (unpacks the release .deb) and `agentchi` (builds the tag) in `packaging/arch/`, with `.SRCINFO`. README section with window rules for Hyprland and Sway
- **Sway**: the dock moves itself with `swaymsg` (Sway ignores a floating X11 window's own move), so the pet keeps its saved position and the panel grows around it. The tray icon was checked in Waybar

## 0.9.0 (2026-12-20)

Care, a quit button, Codex sunglasses and tokens. README rewritten with a short feature list on top.

- **Codex sunglasses**: a passing test run (`go test`, `pytest`, ...) in a Codex session drops the sunglasses, a failing one takes them off. Codex tells hooks the command's output but not its exit code, so Agentchi reads the output (`ok`, `PASS`, `N passed` against `FAIL`, `N failed`, `panic:`, `Traceback`, ...); when it is unclear the glasses stay as they are
- **Codex tokens and cost**: the Codex Stop hook reads the session's rollout (last `token_count`, model of the last turn) with `python3`, locally and over SSH. Cached input is counted as cache read; GPT-5 and Codex models get reference prices (`gpt-5`, `codex`: $1.25 / $10 per million, override in `prices.json`)
- **Quit button**: a power button next to Settings in the panel. Mochi waves goodbye and dissolves (`pet_vanish`, 8 frames, all three themes), then the app quits; clicking Mochi during the 0.7 s plays it backwards and cancels. It calls `POST /ui/quit`, which exists only in the dock window, never on the hook port
- **Reminder times in Settings**: lunch and leave reminders have `-` / `+` buttons (15 minutes a step, which also switch the reminder on) next to the on/off toggle
- **Care** (new art for all three themes: exhausted, full, burp, stretch, drink, tiny Mochis, battery and water bubbles):
  - **Out of quota**: a turn that ends on a rate limit (`StopFailure` with `error: rate_limit`) lays Mochi flat (exhausted pose, error badge, toast "Out of quota, resting"). When the quota data is known, the time it comes back is drawn over the pet and Mochi wakes by herself then; otherwise she stays down until your next prompt. A `quota_auto_resume_fired` notification also wakes her. Other errors still show the usual error pose
  - **Low quota**: below 25% left (Settings: off/10/25/50) the battery bubble shows on Mochi and one toast per window warns "25% quota left, Resets 16:30". The numbers come from Claude Code's status line (`rate_limits.five_hour` and `seven_day`), which only the **CLI** (and IDE terminals) runs: the Claude Desktop Code tab ignores `statusLine` (anthropics/claude-code#41456), so there the low-quota warning stays off while the exhausted pose still works. Only for claude.ai Pro/Max subscribers, and only after the first response of a session. Opt in with `agentchi hooks install --statusline` (also `--ssh HOST`): it wraps your own status line, which keeps printing as before, and `hooks uninstall` puts yours back
  - **Full belly**: between `PreCompact` and `PostCompact` Mochi holds her belly, then burps once with a toast "Claude just forgot a bit / Repeat the key points" (a missing PostCompact times out after 10 minutes)
  - **Tiny Mochis**: every running subagent (`SubagentStart` to `SubagentStop`) pops up as a half-size Mochi beside the pet, works, waves and pops away when done. At most 3 show, then "+N" (they stand on the left of the pet, in the toast's row; a Stop of the session, or a lost SubagentStop after 3 hours, clears them)
  - **Stretch and water reminders** (Settings: stretch off/45/60/90/120 min, default 90; water off/30/45/60/90, default 60): after that much continuous work (no gap of 10 minutes without hook events) Mochi stretches and a toast says "Time to stretch!" with chips Done / Later; every hour a water drop bubble appears with "Sip some water" and chips Drank / Later (Mochi drinks). Later snoozes 15 / 10 minutes; ignoring the toast leaves the bubble for 5 minutes
  - New hooks written by `agentchi hooks install`: `StopFailure`, `PreCompact`, `PostCompact`, `SubagentStart`, `SubagentStop`. **Run it again**; the panel hints at the missing ones. `POST /quota` takes the status line JSON, `GET /api/state` gains `quota`, `exhausted` and per-session `exhausted`, `until`, `compacting`, `burps`, `subagents`; settings `low_quota`, `break`, `water`
  - Settings now scrolls inside the panel
- Fix: the doze zzz bubble rose over the session panel; it now sits on Mochi's head room and can never reach the panel (the hungry bubble moves with it)

## 0.8.1 (2026-12-18)

- Settings: the real whip row is labelled "Real whip" / "Roi thật" (the longer v0.8.0 label wrapped onto two lines)
- Whip toast and README text: the Vietnamese "CHÁT!" and English "WHAP!" are shown as such; README gains "How the whip works" and the `/api/whip` and `internal/whip` entries in Layout

## 0.8.0 (2026-12-18)

The whip. New art for all three themes (whip_hit, run, strike, shake), a shared whip layer (`whip_lash`, 96x48, drawn over the pet), impact sparks, whip cursor, icon and wind, and `whip.wav`.

- **Whip button** on the panel header (or **Shift + click** on Mochi): the pointer becomes a whip; click Mochi or a working session row to hit. Right click or Esc puts it away. A plain click still pokes
- **Effects** (always on): a hit draws the long whip lashing Mochi (320 ms), sparks and "CHAT!" on contact, and plays `whip.wav` twice (100 ms and 270 ms, the second 1.08x, through Web Audio; follows the sound setting). The whip layer may leave the pet's box, so it is cut by the window edge when the pet sits right at the screen edge. Working Mochi runs on the spot for 3 s, 3 s more per hit, with wind and a combo x2 to x5. Idle Mochi runs one lap and looks at you with a "?". Hungry Mochi only shows the hungry bubble. Need and Error always show on top; the whip never changes session state, badge, tray or notifications
- **Strike**: more than 15 hits in one burst (hits less than 10 s apart) and Mochi sits down with a sign for 10 s ("On strike!", sometimes "Fair pay for bots!"; Vietnamese: "Dinh cong!" or "Dung ban mang cho tu ban"). Hits during the strike make her shake her head. It is only an animation: the agent keeps working
- **Real whip** (Settings, off by default): every new burst raises Hurry by 1 (max 3, reset when the turn ends) for the Claude Code sessions that are working. At the next `PostToolUse` hook Agentchi answers with `additionalContext`: general rules (be brisk, never skip tests or safety) once per turn, then "Hurry N/3". A toast "Claude got Hurry N" shows when it was delivered. Claude Code only; Codex sessions are never hurried
- The `PostToolUse` hook command now lets the server's reply through (`curl -sf`, no `>/dev/null`). **Run `agentchi hooks install` again** (and with `--ssh HOST`) and restart open Claude sessions to get the real whip
- `settings.json` gains `real_whip`; `POST /api/settings` takes `RealWhip`. New `POST /api/whip`

## 0.7.0 (2026-12-18)

Mochi gets moods. New art for all three themes (hungry, eat, doze, sunglasses, thought bubbles, reminder toast).

- **Hungry**: no hook event for 45 minutes during working hours (Monday to Friday, 09:00 until the leave time) and Mochi trades sleeping for a hungry face with a rice-bowl bubble. The next prompt or session feeds it (eat, then idle_happy). Click it for a 3 second "Hungry. Feed me a task." note; no sound, no notification
- **Sunglasses**: a Bash command that runs tests (go test, pytest, npm/pnpm/yarn test, cargo test, make test, jest, vitest, mvn/gradle test, ...) and passes drops the sunglasses on Mochi, who keeps them until a test fails (they fall off) or you send the next prompt. Needs the new `PostToolUseFailure` hook. The glasses follow the pet's eyes frame by frame using `glassesOffsets` of each theme's `tags.json`. Optional toast "Tests green. Deal with it." (`test_toast`, off by default)
- **Dozing**: a turn that has been working for 10 minutes without pause shows Mochi nodding off with a blue zzz bubble. The badge stays "working"; a finished turn plays wake, then done
- **Lunch and leave reminders** at 12:00 and 17:30, Monday to Friday: a 15 second toast, one beep (follows the sound setting) and a desktop notification. Each day one line is drawn at random from five meme lines per reminder in Vietnamese or English (never the same as last time; the "Claude still working?" line only while an agent runs). A reminder missed because the computer slept is shown if you wake it within 30 minutes. Times are in `settings.json` (`lunch`, `leave`, or `"off"`)
- **Timers, tokens and cost**: a working row counts the turn (mm:ss); the peek shows turn and whole session, tokens in/out, cache read/write and an estimated cost (~$ at reference API prices; Pro/Max plans are not billed per token); the panel footer adds up today. The Stop hook now runs a tiny `python3 -c` over the transcript (one count per message id) and posts the totals with the usual payload, locally and over SSH; without python3 it posts the plain payload. Override prices with `~/.config/agentchi/prices.json` (`{"opus": [5, 25]}`, dollars per million tokens)
- Settings: hungry delay (off/30/45/60), doze delay (off/5/10/15/30), lunch and leave reminders on/off, show cost on/off. `settings.json` gains `hungry`, `doze`, `lunch`, `leave`, `hide_cost`, `test_toast`; `POST /api/settings` takes the same
- `agentchi hooks install` (also `--ssh HOST`) now also updates an Agentchi hook whose command changed, so the new Stop command replaces the old one in place. **Run it again after updating** (the panel hints at the missing `PostToolUseFailure`) and restart open Claude sessions
- Codex: hungry, dozing, reminders and timers work; sunglasses and token usage need Claude Code's hooks, so they are Claude-only for now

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
