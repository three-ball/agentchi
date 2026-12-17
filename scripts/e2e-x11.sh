#!/bin/bash
# End-to-end check on a throwaway X server (needs Xvfb, openbox, xdotool, curl, xcompmgr; build tag gtk3).
#   scripts/e2e-x11.sh            builds the app and runs the checks
#   E2E_WAYLAND=1 scripts/e2e-x11.sh   the same checks on a headless GNOME compositor (mutter) through XWayland
# Checks: click-through on the empty part of the window, the panel flipping down/right at a screen edge,
# and an Allow/Deny round trip (PermissionRequest hook blocks, a click on the card answers it).
set -u
cd "$(dirname "$0")/.."
go build -tags gtk3 -o /tmp/agentchi-e2e . || exit 1
export HOME=$(mktemp -d)
if [ "${E2E_WAYLAND:-}" = 1 ]; then
  # GNOME's own compositor, headless, with XWayland: needs mutter, xwayland, dbus-run-session (Ubuntu 24.04: mutter 46).
  # The app starts as it would in a GNOME session (XDG_SESSION_TYPE=wayland) and must pick XWayland by itself.
  export XDG_RUNTIME_DIR=$(mktemp -d) XDG_SESSION_TYPE=wayland XDG_CURRENT_DESKTOP=ubuntu:GNOME WAYLAND_DISPLAY=wayland-e2e
  mkdir -p /tmp/.X11-unix 2>/dev/null; chmod 1777 /tmp/.X11-unix 2>/dev/null
  rm -f /tmp/.X11-unix/X0 /tmp/.X0-lock
  dbus-run-session -- mutter --headless --wayland --wayland-display=$WAYLAND_DISPLAY --virtual-monitor 1920x1080 >/dev/null 2>&1 & XVFB=$!
  for _ in $(seq 20); do sleep 0.5; pgrep -x Xwayland >/dev/null && break; done
  sleep 1
  export DISPLAY=:0 XAUTHORITY=$(ls -t "$XDG_RUNTIME_DIR"/.mutter-Xwaylandauth.* | head -1)
  # dbus-run-session gave mutter its own bus; the app only needs one for notifications/tray, which the checks turn off.
  OB= CM=
else
  export DISPLAY=:98
  Xvfb :98 -screen 0 1920x1080x24 >/dev/null 2>&1 & XVFB=$!
  sleep 1; openbox >/dev/null 2>&1 & OB=$!; xcompmgr -n >/dev/null 2>&1 & CM=$!
fi
APP=
trap 'kill $APP $OB $CM $XVFB 2>/dev/null; pkill -x Xwayland 2>/dev/null' EXIT
fail=0; ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fail=1; }
event() { curl -s -X POST "localhost:47821/event" -d "{\"session_id\":\"$1\",\"cwd\":\"/w/$1\",\"hook_event_name\":\"$2\"}"; }
flip() { curl -s localhost:47821/api/state | python3 -c "import sys,json; f=json.load(sys.stdin)['flip']; print(f['x'], f['y'])"; }
under() { xdotool mousemove "$1" "$2"; sleep 0.3; xdotool getmouselocation --shell | sed -n 's/^WINDOW=//p'; }

start() {  # (the app is killed and restarted) # start RIGHT BOTTOM: pet's window corner
  [ -n "$APP" ] && kill $APP 2>/dev/null; sleep 0.5; mkdir -p "$HOME/.config/agentchi"
  echo "{\"right\":$1,\"bottom\":$2}" > "$HOME/.config/agentchi/window.json"
  AGENTCHI_NOTIFY=0 AGENTCHI_TRAY=0 /tmp/agentchi-e2e >/dev/null 2>&1 & APP=$!
  sleep 4
}

# 1. Click-through: pet at the bottom-right. The pet takes the mouse, the empty window corner does not.
start 1900 1060
empty=$(under 1710 870); pet=$(under 1836 1010)  # empty first: hovering the pet opens the panel
[ "$pet" != "$empty" ] && ok "empty corner of the window is click-through" || bad "empty corner still takes the mouse (window $empty)"

# 1b. GNOME on Wayland: the app chose XWayland by itself, shows on every workspace, and stays above a raised window.
if [ "${E2E_WAYLAND:-}" = 1 ]; then
  pet=$(xdotool search --onlyvisible --name agentchi | tail -1)
  st=$(xprop -id "$pet" _NET_WM_STATE)
  case "$st" in *ABOVE*) ok "window is above (XWayland)";; *) bad "no _NET_WM_STATE_ABOVE: $st";; esac
  case "$st" in *STICKY*) ok "window is on all workspaces";; *) bad "not sticky: $st";; esac
  case "$st" in *SKIP_TASKBAR*) ok "window is out of the taskbar";; *) bad "taskbar not skipped: $st";; esac
  xterm -geometry 80x30+1500+700 -e sleep 30 >/dev/null 2>&1 & XT=$!
  sleep 2; xw=$(xdotool search --class xterm | head -1); xdotool windowactivate "$xw" 2>/dev/null; xdotool windowraise "$xw"; sleep 0.7
  top=$(xprop -root _NET_CLIENT_LIST_STACKING | sed 's/.*, //')
  [ "$((top))" = "$((pet))" ] && ok "pet stays above a raised, focused window" || bad "top of stack is $top, pet is $pet"
  kill $XT 2>/dev/null
fi

# 2. Flip: pet in the top-left corner, open the panel by hovering the pet.
start 128 144
event a UserPromptSubmit; event b Notification; sleep 7
xdotool mousemove 63 100; sleep 1.5
[ "$(flip)" = "True True" ] && ok "panel flips down and right in the top-left corner" || bad "flip is '$(flip)', want 'True True'"

# 3. No flip in the middle of the screen.
start 1000 800
event a UserPromptSubmit; sleep 1
xdotool mousemove 936 760; sleep 1.5
[ "$(flip)" = "False False" ] && ok "panel opens up and left in the middle of the screen" || bad "flip is '$(flip)', want 'False False'"

# 4. Permission card: the hook command blocks until the Allow button is clicked, and prints Claude Code's answer.
start 1000 800
PAY='{"session_id":"p1","cwd":"/w/shop","hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"npm test"},"permission_suggestions":[{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"npm test:*"}],"behavior":"allow","destination":"localSettings"},{"type":"setMode","mode":"acceptEdits","destination":"session"}]}'
HOOK='curl -s -m 125 -X POST "http://127.0.0.1:47821/permission?host=e2e" --data-binary @- 2>/dev/null || true'
card_click() { # card_click Y_FROM_WINDOW_BOTTOM X_FROM_WINDOW_LEFT: click a card button (layout is anchored bottom-right)
  eval "$(xdotool search --onlyvisible --name agentchi | tail -1 | xargs xdotool getwindowgeometry --shell)"
  xdotool mousemove $((X + $2)) $((Y + HEIGHT - $1)); sleep 0.4; xdotool click 1; sleep 1
}
echo "$PAY" | bash -c "$HOOK" > "$HOME/allow.out" & H=$!
sleep 2; xdotool mousemove 1 1
card_click 221 117   # Allow
wait $H
grep -q '"behavior":"allow"' "$HOME/allow.out" && ok "Allow button answers the blocked hook" || bad "no allow answer: $(cat $HOME/allow.out)"
echo "$PAY" | bash -c "$HOOK" > "$HOME/deny.out" & H=$!
sleep 2; xdotool mousemove 1 1
card_click 221 300   # Deny
wait $H
grep -q '"behavior":"deny"' "$HOME/deny.out" && ok "Deny button answers the blocked hook" || bad "no deny answer: $(cat $HOME/deny.out)"
echo "$PAY" | bash -c "$HOOK" > "$HOME/sug.out" & H=$!
sleep 2; xdotool mousemove 1 1
card_click 181 200   # first suggestion ("Always allow ...")
wait $H
grep -q '"updatedPermissions"' "$HOME/sug.out" && ok "a suggested option is passed back as updatedPermissions" || bad "no updatedPermissions: $(cat $HOME/sug.out)"
[ "$(curl -s -o /dev/null -w %{http_code} localhost:47821/ui/permissions)" = 404 ] && ok "answers are not reachable on the hook port" || bad "/ui/permissions is served on the hook port"

# 5. Codex: hooks installed by `agentchi hooks install --agent codex` post with agent=codex; Allow answers in Codex's shape.
mkdir -p "$HOME/.codex"; AGENTCHI_ADDR=127.0.0.1:47821 /tmp/agentchi-e2e hooks install --agent codex >/dev/null
CXPERM=$(python3 -c "import json,os; print(json.load(open(os.environ['HOME']+'/.codex/hooks.json'))['hooks']['PermissionRequest'][0]['hooks'][0]['command'])")
CXPAY='{"session_id":"cx1","cwd":"/w/codexproj","hook_event_name":"PermissionRequest","model":"gpt-5","turn_id":"t1","tool_name":"Bash","tool_input":{"command":"npm test"}}'
echo "$CXPAY" | bash -c "$CXPERM" > "$HOME/cx.out" & H=$!
sleep 2; xdotool mousemove 1 1
card_click 148 117   # Allow (no suggestions on a Codex card, so the buttons sit lower)
wait $H
grep -q '"behavior":"allow"' "$HOME/cx.out" && ! grep -q updatedPermissions "$HOME/cx.out" && ok "Codex Allow answers in Codex's shape" || bad "no Codex allow answer: $(cat $HOME/cx.out)"
[ "$(curl -s localhost:47821/api/state | python3 -c "import sys,json; print([s['agent'] for s in json.load(sys.stdin)['sessions'] if s['id']=='cx1'][0])")" = codex ] && ok "session is labelled codex" || bad "session not labelled codex"
exit $fail
