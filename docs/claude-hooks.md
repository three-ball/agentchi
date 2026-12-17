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

**Remote machines (SSH)** are not wired up yet: the plan is an SSH reverse tunnel that Agentchi
owns, so hooks on the server can keep posting to `127.0.0.1:47821`. Until then you can run
`ssh -R 47821:127.0.0.1:47821 your-server` by hand and install the same hooks there.
