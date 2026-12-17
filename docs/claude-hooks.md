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
| Notification, PermissionRequest | need |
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
