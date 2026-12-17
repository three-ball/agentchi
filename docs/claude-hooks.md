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
| UserPromptSubmit, PostToolUse | working (PostToolUse flips back after you approve a prompt) |
| Notification | need |
| PermissionRequest | need, and the dock can answer it (see below) |
| Stop | done |
| StopFailure | error |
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

The last message of a session (the panel's peek) comes from `last_assistant_message` in the `Stop` payload.
