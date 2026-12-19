# Connect Claude Code

## One command

```bash
agentchi hooks install      # merges the hooks into ~/.claude/settings.json, keeps a backup (settings.json.agentchi.bak)
agentchi hooks status
agentchi hooks uninstall    # removes only the hooks Agentchi added
```

Claude Desktop's Code tab and the `claude` CLI both read this file, so local sessions from either show up.
The rest of this page explains what the command writes.

## By hand

Agentchi listens on `127.0.0.1:47821`. Claude Code hooks POST their JSON payload to it.
Add this to `~/.claude/settings.json` (merge with your existing `hooks` block):

```json
{
  "hooks": {
    "SessionStart":     [{ "hooks": [{ "type": "command", "command": "curl -s -m 2 -X POST \"http://127.0.0.1:47821/event?host=$(hostname)\" --data-binary @- >/dev/null || true" }] }],
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "curl -s -m 2 -X POST \"http://127.0.0.1:47821/event?host=$(hostname)\" --data-binary @- >/dev/null || true" }] }],
    "Notification":     [{ "hooks": [{ "type": "command", "command": "curl -s -m 2 -X POST \"http://127.0.0.1:47821/event?host=$(hostname)\" --data-binary @- >/dev/null || true" }] }],
    "Stop":             [{ "hooks": [{ "type": "command", "command": "curl -s -m 2 -X POST \"http://127.0.0.1:47821/event?host=$(hostname)\" --data-binary @- >/dev/null || true" }] }],
    "SessionEnd":       [{ "hooks": [{ "type": "command", "command": "curl -s -m 2 -X POST \"http://127.0.0.1:47821/event?host=$(hostname)\" --data-binary @- >/dev/null || true" }] }]
  }
}
```

The `|| true` keeps Claude Code working when Agentchi is not running.

| Claude Code event | Pet state |
|---|---|
| SessionStart | idle |
| UserPromptSubmit, PostToolUse, PostToolUseFailure | working (PostToolUse flips back after you approve a prompt). The PostToolUse command lets the server answer: with the real whip on it replies `{"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":"... Hurry N/3."}}`, otherwise nothing. A Bash test command that passes (PostToolUse) puts sunglasses on Mochi; one that fails (PostToolUseFailure) takes them off |
| Notification | need |
| PermissionRequest | need, and the dock can answer it (see below) |
| Stop | done. `hooks install` writes a Stop command that first runs a small `python3 -c` over `transcript_path` and posts the token totals (`agentchi_usage`) with the payload; without python3 it posts the plain payload. The hook then **waits for a reply card** (timeout 130 s, see below) |
| StopFailure | error. With `error: rate_limit` Mochi shows the exhausted pose (and the time the quota is back, if the status line reported it) |
| PreCompact, PostCompact | no state change: Mochi gets a full belly while Claude compacts, then burps |
| SubagentStart, SubagentStop | no state change: a tiny Mochi per running subagent (`agent_id`) |
| SessionEnd | session removed |

**Remote machines (SSH).** Agentchi can keep an SSH reverse tunnel open for you and install the hooks on the server:

```sh
agentchi hooks install --ssh my-server     # needs python3 and curl on the server
```

This edits `~/.claude/settings.json` on the server (same rules as locally: other keys kept, backup
`settings.json.agentchi.bak`, safe to repeat) and remembers `my-server` in `~/.config/agentchi/hosts.json`.
When Agentchi starts it runs `ssh -N -R 127.0.0.1:47821:127.0.0.1:47821 my-server` for every host in that file
and reconnects with backoff when the link drops. It uses your normal `ssh`, so `~/.ssh/config`, keys, agent and
`ProxyJump` all work; it must log in without a password prompt (`BatchMode`). Hooks on the server show up with
the server's hostname. Manage hosts with `agentchi hosts list|add|remove`; remove the hooks with
`agentchi hooks uninstall --ssh my-server`. Set `"remote_port"` in a host entry if 47821 is taken on the server.
Restart Claude sessions already running on the server: hooks load at session start.

## Allow / Deny (PermissionRequest)

`agentchi hooks install` adds a blocking `PermissionRequest` hook next to the others. By hand:

```json
"PermissionRequest": [{ "hooks": [{ "type": "command", "timeout": 130,
  "command": "curl -s -m 125 -X POST \"http://127.0.0.1:47821/permission?host=$(hostname)\" --data-binary @- 2>/dev/null || true" }] }]
```

Claude Code sends the request (tool name, tool input, `permission_suggestions`) on stdin. Agentchi shows a card and
answers with the JSON Claude Code expects on stdout:

```json
{"hookSpecificOutput": {"hookEventName": "PermissionRequest", "decision": {"behavior": "allow"}}}
{"hookSpecificOutput": {"hookEventName": "PermissionRequest", "decision": {"behavior": "deny", "message": "Denied from Agentchi", "interrupt": false}}}
```

Picking a suggestion allows the request and sends that suggestion back unchanged as `updatedPermissions`.
No answer is an empty stdout (HTTP 204): Claude Code then asks in the terminal. That happens when Agentchi is not running,
nobody answers within 110 seconds (the hook timeout is 130), the SSH tunnel is down, or the session moves on
(`Stop`, `UserPromptSubmit`, `SessionEnd`, `SessionStart`) while the card waits.

### Reply cards (the Stop hook)

When a session stops, the dock shows a card with your reply templates (Settings: Reply card, 30 s by default; the templates are edited there too). The `Stop` hook stays open while the card is up. If you tap a template the hook prints `{"decision":"block","reason":"The user replied from Agentchi: <text>"}`, so Claude Code carries on with that text; if you tap Dismiss, type in the terminal, or the time runs out, it prints nothing and the turn ends as usual. Only the dock window can tap a card, never a remote machine, even over an SSH tunnel. Claude Code limits how many times in a row a Stop hook may continue a turn; each tap is one.

The last message of a session (the panel's peek) comes from `last_assistant_message` in the `Stop` payload.

## Answering questions (AskUserQuestion) and what hooks cannot do

Research notes, from the Claude Code docs (hooks and Agent SDK "user input" pages). Not tested against a live Claude Code
(the machine that built this had no login), so the first real run is the real test.

- `AskUserQuestion` has `tool_input.questions[]`: `question`, `header`, `options[]` (`label`, `description`), `multiSelect`.
- A hook can answer it by returning the **whole** input back with an `answers` object: question text -> answer.
  - `PreToolUse` (documented): `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow","updatedInput":{"questions":[...original...],"answers":{"Which framework?":"React"}}}}`. `AskUserQuestion` needs `updatedInput` together with `allow`.
  - `PermissionRequest`: `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow","updatedInput":{...}}}}`. The docs say "AskUserQuestion ... need this field" but do not say that this event fires for questions, so Agentchi installs the `PreToolUse` route (matcher `AskUserQuestion`) and also understands the other.
  - The value is the option `label`; for multi-select, labels joined with `, `; **free text is allowed**: the text itself is the value (the SDK docs: use the custom text, not the word "Other").
- Agentchi posts both to `/permission`. It answers with `updatedInput = tool_input + answers`; "Reply in terminal" or no answer prints nothing and Claude asks in the terminal.
- `Notification` hooks cannot block, answer or change anything (decision control: none). They are only a signal, so they cannot carry a reply.
- **Not possible with hooks:** typing a reply to a plain-text question (Claude ends its turn with a question, no tool). The turn is over, `Stop` can only block (`decision: block` + `reason`, which makes Claude continue with that reason as feedback, capped at 8 in a row) and cannot write a new user message. Only `AskUserQuestion` has an answer channel.

The text of Claude's last message in the `Stop` payload (`last_assistant_message`) feeds the toast and notification summary;
`transcript_path` may lag behind, so Agentchi does not read it.


## Quota from the status line (optional)

The low-quota warning and the "comes back at 16:30" time need the numbers Claude Code gives only to a status line command (`rate_limits.five_hour.used_percentage`, `resets_at`, and the same for `seven_day`; claude.ai Pro/Max only, after the first response of a session). `agentchi hooks install --statusline` (also `--ssh HOST`) points `statusLine` at a small wrapper that posts that JSON to Agentchi (`POST /quota`, in the background, 1 s limit) and then runs your own status line command on the same input, so what you see does not change. The wrapper keeps your command in `B='<base64>'` at the front, and `agentchi hooks uninstall` writes it back (or removes `statusLine` if you had none). Without a status line of your own the line stays empty, and Claude Code then hides a few footer hints, which is why this is opt-in.

Only the CLI (and terminals inside IDEs) run the status line. The Claude Desktop app's Code tab ignores `statusLine` (open issue anthropics/claude-code#41456 when this was written), so there the exhausted pose still works, from the `StopFailure` hook, but it cannot show the time the quota is back, and there is no low-quota warning.
