#!/usr/bin/env bash
# Send a fake Claude Code hook event to a running Agentchi.
# Usage: scripts/fake-event.sh <working|need|done|error|idle|end> [session-id] [project-name]
set -euo pipefail
status="${1:?usage: $0 <working|need|done|error|idle|end> [session-id] [project-name]}"
sid="${2:-demo-1}"
proj="${3:-demo-project}"
addr="${AGENTCHI_ADDR:-127.0.0.1:47821}"
case "$status" in
  working) ev=UserPromptSubmit ;;
  need)    ev=Notification ;;
  done)    ev=Stop ;;
  error)   ev=StopFailure ;;
  idle)    ev=SessionStart ;;
  end)     ev=SessionEnd ;;
  *) echo "unknown status: $status" >&2; exit 1 ;;
esac
curl -fsS -m 2 -X POST "http://$addr/event?host=$(hostname)" \
  -d "{\"session_id\":\"$sid\",\"cwd\":\"/work/$proj\",\"hook_event_name\":\"$ev\"}"
echo "sent $ev for $proj ($sid)"
