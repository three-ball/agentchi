# Connect Codex CLI

Codex sessions show up in the same Mochi pet as Claude Code ones: working, needs you, done, with a toast that carries the first sentence of Codex's last message. Each session has a small tag, **CC** (Claude Code) or **CX** (Codex).

![Panel with Codex and Claude sessions](images/codex-panel.png)
![Done toast for a Codex session](images/codex-toast.png)

## One command

```bash
agentchi hooks install --agent codex            # merges the hooks into ~/.codex/hooks.json, keeps a backup (hooks.json.agentchi.bak)
agentchi hooks status --agent codex
agentchi hooks uninstall --agent codex          # removes only the hooks Agentchi added
agentchi hooks install --agent codex --ssh HOST # same on a server (needs python3 and curl there)
```

Other hooks in the file are kept. Safe to repeat.

## Trust the hooks once

Codex does not run a new or changed hook until you have reviewed it. After installing, open Codex and run `/hooks`, then trust the Agentchi hooks. Run it again if you reinstall after an Agentchi update (Codex trusts a hook by its hash). Hooks that are not trusted are skipped silently and the pet stays asleep.

## What is installed

| Codex event | Pet state | Notes |
|---|---|---|
| `SessionStart` | idle | |
| `UserPromptSubmit`, `PreToolUse` | working | |
| `PostToolUse` | working | a test command (`go test`, `pytest`, `npm test`, ...) also decides the sunglasses, see below |
| `PermissionRequest` | needs you | blocks; Allow / Deny in the dock (timeout 130 s) |
| `Interrupt` | idle | Esc pressed |
| `SessionEnd` | removed | |
| `Stop` | done | `last_assistant_message` becomes the toast and notification summary. The token totals of the rollout travel with it |

Every hook posts to `127.0.0.1:47821` with `agent=codex` in the URL; that is how the dock tags the session. On a server, the usual SSH tunnel carries it (see the README).

## Sunglasses and tokens

- **Sunglasses.** Codex's `PostToolUse` hook carries the command and what it printed, but no exit code, so Agentchi judges a test run by its output: `ok`, `PASS`, `N passed`, `test result: ok` mean green; `FAIL`, `N failed`, `panic:`, `Traceback` mean red. Unclear output leaves the glasses as they were. A new prompt takes them off.
- **Tokens and cost.** The `Stop` hook runs a small `python3 -c` over `transcript_path` (the rollout): the last `token_count` event is the running total, the last `turn_context` names the model. Without python3 (or if Codex changes the format, which its docs warn can happen) the plain payload is posted and no tokens show. Prices are reference API prices for GPT-5 style models; change them in `~/.config/agentchi/prices.json`.

## Allow / Deny

When Codex asks for approval, the `PermissionRequest` hook waits for the dock. **Allow** prints `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow"}}}`, **Deny** prints the same with `"behavior":"deny"` and a message. Codex offers no "always allow" options through this hook, so the card has just the two buttons. No answer in about 110 s, Agentchi not running, or "answer in the terminal": the hook prints nothing and Codex asks in its own prompt.

## Limits

- Codex has no `Notification` or `StopFailure` hook, so there is no Error state for Codex. `Interrupt` (Esc) ends the turn and `SessionEnd` removes the session. A Codex session that is Working but silent for 30 minutes is shown as Idle.
- "Approve for me" starts a helper (guardian) session for each approval. Agentchi ignores it by reading its rollout (`transcript_path`); this works for local Codex only, on a server the 30 minute rule clears them.
- No question cards (Codex has no `AskUserQuestion`).
- The "missing hooks" hint on SSH servers only checks Claude Code hooks; locally, Codex is checked once it was installed.
- Remote status over `--ssh` for Codex works with `agentchi hooks status --agent codex --ssh HOST`.
