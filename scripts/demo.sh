#!/usr/bin/env bash
# Walk the pet through every state. Run while Agentchi is open.
set -euo pipefail
d="$(dirname "$0")"
for s in idle working need done error idle; do
  "$d/fake-event.sh" "$s" demo-1 blog-api; sleep 4
done
"$d/fake-event.sh" end demo-1 blog-api
