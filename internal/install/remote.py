# Agentchi remote hook installer. Sent to the remote machine over `ssh host python3 - ...`.
# Mirrors internal/install/install.go: same marker, events, backup and atomic write.
import json, os, sys

MARKER = "# agentchi"
EVENTS = ["SessionStart", "UserPromptSubmit", "PostToolUse", "Notification", "PermissionRequest", "PreToolUse", "Stop", "SessionEnd"]
CODEX_EVENTS = ["SessionStart", "UserPromptSubmit", "PreToolUse", "PermissionRequest", "PostToolUse", "Stop"]
PERMISSION_TIMEOUT = 130  # seconds; must outlast the server wait (110 s) and the curl limit (125 s)


def events_of(agent):
    return CODEX_EVENTS if agent == "codex" else EVENTS


def command(addr, agent):
    q = "&agent=codex" if agent == "codex" else ""
    return ('curl -s -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- '
            '>/dev/null 2>&1 || true %s' % (addr, q, MARKER))


def permission_command(addr, agent):
    q = "&agent=codex" if agent == "codex" else ""
    return ('curl -s -m 125 -X POST "http://%s/permission?host=$(hostname)%s" --data-binary @- '
            '2>/dev/null || true %s' % (addr, q, MARKER))


def hook_entry(ev, addr, agent):
    h = {"type": "command", "command": command(addr, agent)}
    e = {"hooks": [h]}
    if agent == "codex":
        e["matcher"] = ""
        if ev == "PermissionRequest":
            h["command"] = permission_command(addr, agent)
            h["timeout"] = PERMISSION_TIMEOUT
        return e
    if ev in ("PermissionRequest", "PreToolUse"):
        h["command"] = permission_command(addr, agent)
        h["timeout"] = PERMISSION_TIMEOUT
    if ev == "PreToolUse":
        e["matcher"] = "AskUserQuestion"
    return e


def load(path):
    if not os.path.exists(path):
        return {}
    with open(path) as f:
        text = f.read()
    if not text.strip():
        return {}
    try:
        m = json.loads(text)
    except ValueError as e:
        sys.exit("%s is not valid JSON: %s" % (path, e))
    if not isinstance(m, dict):
        sys.exit("%s is not a JSON object" % path)
    return m


def save(path, m):
    d = os.path.dirname(path)
    if d and not os.path.isdir(d):
        os.makedirs(d)
    if os.path.exists(path):
        bak = path + ".agentchi.bak"
        if not os.path.exists(bak):
            with open(path) as f, open(bak, "w") as g:
                g.write(f.read())
            os.chmod(bak, 0o600)
    tmp = path + ".agentchi.tmp"
    with open(tmp, "w") as f:
        f.write(json.dumps(m, indent=2, ensure_ascii=False) + "\n")
    os.rename(tmp, path)


def ours(entry):
    if not isinstance(entry, dict):
        return False
    for h in entry.get("hooks") or []:
        if isinstance(h, dict) and str(h.get("command", "")).strip().endswith(MARKER):
            return True
    return False


def install(path, addr, agent):
    m = load(path)
    hooks = m.get("hooks")
    if hooks is None:
        hooks = {}
    if not isinstance(hooks, dict):
        sys.exit('"hooks" in settings.json is not an object')
    added = []
    for ev in events_of(agent):
        lst = hooks.get(ev)
        if lst is None:
            lst = []
        if not isinstance(lst, list):
            sys.exit("hooks.%s is not a list" % ev)
        if any(ours(e) for e in lst):
            continue
        lst.append(hook_entry(ev, addr, agent))
        hooks[ev] = lst
        added.append(ev)
    if added:
        m["hooks"] = hooks
        save(path, m)
    return added


def uninstall(path):
    m = load(path)
    hooks = m.get("hooks")
    if not isinstance(hooks, dict):
        return []
    removed = []
    for ev in list(hooks):
        lst = hooks[ev]
        if not isinstance(lst, list):
            continue
        keep = [e for e in lst if not ours(e)]
        if len(keep) == len(lst):
            continue
        removed.append(ev)
        if keep:
            hooks[ev] = keep
        else:
            del hooks[ev]
    if removed:
        if not hooks:
            del m["hooks"]
        save(path, m)
    return sorted(removed)


def status(path, agent):
    hooks = load(path).get("hooks")
    if not isinstance(hooks, dict):
        return []
    return [ev for ev in events_of(agent) if isinstance(hooks.get(ev), list) and any(ours(e) for e in hooks[ev])]


def main():
    action, addr, path = sys.argv[1], sys.argv[2], sys.argv[3]
    agent = sys.argv[4] if len(sys.argv) > 4 else "claude"
    path = os.path.expanduser(path)
    fn = {"install": lambda: install(path, addr, agent), "uninstall": lambda: uninstall(path), "status": lambda: status(path, agent)}
    if action not in fn:
        sys.exit("unknown action " + action)
    print(json.dumps({"path": path, "events": fn[action]()}))


main()
