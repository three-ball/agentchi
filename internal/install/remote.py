# Agentchi remote hook installer. Sent to the remote machine over `ssh host python3 - ...`.
# Mirrors internal/install/install.go: same marker, events, backup and atomic write.
import base64, json, os, re, sys

MARKER = "# agentchi"
EVENTS = ["SessionStart", "UserPromptSubmit", "PostToolUse", "PostToolUseFailure", "Notification", "PermissionRequest", "PreToolUse", "Stop", "StopFailure", "PreCompact", "PostCompact", "SubagentStart", "SubagentStop", "SessionEnd"]
CODEX_EVENTS = ["SessionStart", "UserPromptSubmit", "PreToolUse", "PermissionRequest", "PostToolUse", "Stop", "Interrupt", "SessionEnd"]
PERMISSION_TIMEOUT = 130  # seconds; must outlast the server wait (110 s) and the curl limit (125 s)


def events_of(agent):
    return CODEX_EVENTS if agent == "codex" else EVENTS


USAGE_SCRIPT = """import sys,json
d=json.load(sys.stdin)
m={}
for l in open(d["transcript_path"]):
    try:
        o=json.loads(l)
        g=o["message"]
        u=g["usage"]
        if o.get("type")=="assistant" and not o.get("isSidechain"):
            m[g.get("id") or o.get("uuid")]=(g.get("model") or "",u)
    except Exception:
        pass
b={}
for k,u in m.values():
    r=b.setdefault(k,[0,0,0,0])
    for i,n in enumerate(("input_tokens","output_tokens","cache_read_input_tokens","cache_creation_input_tokens")):
        r[i]+=int(u.get(n) or 0)
d["agentchi_usage"]={"by_model":b}
print(json.dumps(d))"""


CODEX_USAGE_SCRIPT = """import sys,json
d=json.load(sys.stdin)
t={}
m=""
for l in open(d["transcript_path"]):
    try:
        o=json.loads(l)
        p=o["payload"]
        if o.get("type")=="turn_context" and p.get("model"):
            m=p["model"]
        elif o.get("type")=="event_msg" and p.get("type")=="token_count" and p.get("info"):
            t=p["info"]["total_token_usage"]
    except Exception:
        pass
if t:
    c=int(t.get("cached_input_tokens") or 0)
    d["agentchi_usage"]={"by_model":{m:[max(int(t.get("input_tokens") or 0)-c,0),int(t.get("output_tokens") or 0),c,0]}}
    print(json.dumps(d))"""


SKIP_HELPER = ('D=$(cat); F=$(printf \'%s\' "$D" | sed -n \'s/.*"transcript_path" *: *"\\([^"]*\\)".*/\\1/p\'); '
               'head -n1 "$F" 2>/dev/null | grep -q \'"subagent"\' && exit 0; ')


def stop_command(addr, agent):
    q = "&agent=codex" if agent == "codex" else ""
    script = CODEX_USAGE_SCRIPT if agent == "codex" else USAGE_SCRIPT
    pre = SKIP_HELPER if agent == "codex" else "D=$(cat); "
    return ('%sU=$(printf \'%%s\' "$D" | python3 -c \'%s\' 2>/dev/null); printf \'%%s\' "${U:-$D}" | curl -s -m 2 -X POST '
            '"http://%s/event?host=$(hostname)%s" --data-binary @- >/dev/null 2>&1 || true %s'
            % (pre, script, addr, q, MARKER))


def command(addr, agent):
    q = "&agent=codex" if agent == "codex" else ""
    if agent == "codex":
        return (SKIP_HELPER + 'printf \'%%s\' "$D" | curl -s -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- '
                '>/dev/null 2>&1 || true %s' % (addr, q, MARKER))
    return ('curl -s -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- '
            '>/dev/null 2>&1 || true %s' % (addr, q, MARKER))


def post_tool_command(addr, agent):
    q = "&agent=codex" if agent == "codex" else ""
    return ('curl -sf -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- '
            '2>/dev/null || true %s' % (addr, q, MARKER))


def permission_command(addr, agent):
    q = "&agent=codex" if agent == "codex" else ""
    return ('curl -s -m 125 -X POST "http://%s/permission?host=$(hostname)%s" --data-binary @- '
            '2>/dev/null || true %s' % (addr, q, MARKER))


def hook_entry(ev, addr, agent):
    h = {"type": "command", "command": command(addr, agent)}
    e = {"hooks": [h]}
    if agent == "codex":
        e["matcher"] = ""
        if ev == "Stop":
            h["command"] = stop_command(addr, agent)
        if ev == "PermissionRequest":
            h["command"] = permission_command(addr, agent)
            h["timeout"] = PERMISSION_TIMEOUT
        return e
    if ev == "Stop":
        h["command"] = stop_command(addr, agent)
    if ev == "PostToolUse":
        h["command"] = post_tool_command(addr, agent)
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
        want = hook_entry(ev, addr, agent)
        has = False
        stale = False
        for i, e in enumerate(lst):
            if ours(e):
                has = True
                if e != want:  # an older version's command: replace it in place
                    lst[i] = want
                    stale = True
        if has and not stale:
            continue
        if not has:
            lst.append(want)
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


STATUS_MARKER = "# agentchi-statusline"


def statusline_command(addr, orig):
    b = base64.b64encode(orig.encode()).decode()
    cmd = ('B=\'%s\'; D=$(cat); printf \'%%s\' "$D" | curl -s -m 1 -X POST "http://%s/quota?host=$(hostname)" '
           '--data-binary @- >/dev/null 2>&1 &' % (b, addr))
    if orig:
        cmd += ' printf \'%s\' "$D" | eval "$(printf %s "$B" | base64 -d)"'
    return cmd + " " + STATUS_MARKER


def status_is_ours(cmd):
    return isinstance(cmd, str) and cmd.strip().endswith(STATUS_MARKER)


def status_orig(cmd):
    m = re.match(r"^B='([A-Za-z0-9+/=]*)';", cmd)
    return base64.b64decode(m.group(1)).decode() if m else ""


def install_statusline(path, addr):
    m = load(path)
    sl = m.get("statusLine")
    if sl is None:
        sl = {}
    if not isinstance(sl, dict):
        sys.exit('"statusLine" in settings.json is not an object')
    cmd = sl.get("command", "")
    t = sl.get("type", "")
    if t and t != "command":
        sys.exit('statusLine type "%s" is not supported' % t)
    orig = status_orig(cmd) if status_is_ours(cmd) else cmd
    want = statusline_command(addr, orig)
    if cmd == want and sl.get("type") == "command":
        return False
    sl["type"], sl["command"] = "command", want
    m["statusLine"] = sl
    save(path, m)
    return True


def uninstall_statusline(path):
    m = load(path)
    sl = m.get("statusLine")
    if not isinstance(sl, dict) or not status_is_ours(sl.get("command")):
        return False
    orig = status_orig(sl["command"])
    if orig:
        sl["command"] = orig
    else:
        del m["statusLine"]
    save(path, m)
    return True


def statusline_status(path):
    sl = load(path).get("statusLine")
    return isinstance(sl, dict) and status_is_ours(sl.get("command"))


def main():
    action, addr, path = sys.argv[1], sys.argv[2], sys.argv[3]
    agent = sys.argv[4] if len(sys.argv) > 4 else "claude"
    path = os.path.expanduser(path)
    sline = len(sys.argv) > 5 and sys.argv[5] == "statusline"
    fn = {"install": lambda: install(path, addr, agent), "uninstall": lambda: uninstall(path), "status": lambda: status(path, agent)}
    if action not in fn:
        sys.exit("unknown action " + action)
    out = {"path": path, "events": fn[action]()}
    if agent == "claude":  # the status line belongs to Claude Code; uninstall always puts the user's own back
        if action == "install" and sline:
            out["statusline"] = install_statusline(path, addr)
        elif action == "uninstall":
            out["statusline"] = uninstall_statusline(path)
        elif action == "status":
            out["statusline"] = statusline_status(path)
    print(json.dumps(out))


main()
