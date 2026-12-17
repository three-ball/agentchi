#!/bin/bash
# End-to-end check on a throwaway X server (needs Xvfb, openbox, xdotool, curl, xcompmgr; build tag gtk3).
#   scripts/e2e-x11.sh            builds the app and runs the checks
# Checks: click-through on the empty part of the window, and the panel flipping down/right at a screen edge.
set -u
cd "$(dirname "$0")/.."
go build -tags gtk3 -o /tmp/agentchi-e2e . || exit 1
export DISPLAY=:98 HOME=$(mktemp -d)
Xvfb :98 -screen 0 1920x1080x24 >/dev/null 2>&1 & XVFB=$!
sleep 1; openbox >/dev/null 2>&1 & OB=$!; xcompmgr -n >/dev/null 2>&1 & CM=$!
APP=
trap 'kill $APP $OB $CM $XVFB 2>/dev/null' EXIT
fail=0; ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fail=1; }
event() { curl -s -X POST "localhost:47821/event" -d "{\"session_id\":\"$1\",\"cwd\":\"/w/$1\",\"hook_event_name\":\"$2\"}"; }
flip() { curl -s localhost:47821/api/state | python3 -c "import sys,json; f=json.load(sys.stdin)['flip']; print(f['x'], f['y'])"; }
under() { xdotool mousemove "$1" "$2"; sleep 0.3; xdotool getmouselocation --shell | sed -n 's/^WINDOW=//p'; }

start() { # start RIGHT BOTTOM: pet's window corner
  [ -n "$APP" ] && kill $APP 2>/dev/null; sleep 0.5; mkdir -p "$HOME/.config/agentchi"
  echo "{\"right\":$1,\"bottom\":$2}" > "$HOME/.config/agentchi/window.json"
  AGENTCHI_NOTIFY=0 AGENTCHI_TRAY=0 /tmp/agentchi-e2e >/dev/null 2>&1 & APP=$!
  sleep 4
}

# 1. Click-through: pet at the bottom-right. The pet takes the mouse, the empty window corner does not.
start 1900 1060
empty=$(under 1710 870); pet=$(under 1836 1010)  # empty first: hovering the pet opens the panel
[ "$pet" != "$empty" ] && ok "empty corner of the window is click-through" || bad "empty corner still takes the mouse (window $empty)"

# 2. Flip: pet in the top-left corner, open the panel by clicking the pet.
start 128 144
event a UserPromptSubmit; event b Notification; sleep 7
xdotool mousemove 63 100; sleep 0.3; xdotool click 1; sleep 1.5
[ "$(flip)" = "True True" ] && ok "panel flips down and right in the top-left corner" || bad "flip is '$(flip)', want 'True True'"

# 3. No flip in the middle of the screen.
start 1000 800
event a UserPromptSubmit; sleep 1
xdotool mousemove 936 760; sleep 0.3; xdotool click 1; sleep 1.5
[ "$(flip)" = "False False" ] && ok "panel opens up and left in the middle of the screen" || bad "flip is '$(flip)', want 'False False'"
exit $fail
