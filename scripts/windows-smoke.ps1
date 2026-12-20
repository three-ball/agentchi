# Windows smoke test: run it with  powershell -ExecutionPolicy Bypass -File windows-smoke.ps1 [-Dir <folder with agentchi.exe>]
# Agentchi must be running. It sends fake hook events and walks through the card flows.
param([string]$Dir = $PSScriptRoot)
$ErrorActionPreference = "Continue"
$u = "http://127.0.0.1:47821"
function Step($t) { Write-Host "`n== $t" -ForegroundColor Cyan }
function Send($e, $extra = "", $q = "") { Invoke-RestMethod -Method Post -Uri "$u/event?via=agentchi$q" -ContentType "application/json" -Body ('{"session_id":"s1","cwd":"D:\\WS\\demo","hook_event_name":"' + $e + '"' + $extra + '}') | Out-Null }

Step "1 CLI: version and hooks status (printed in this window)"
& "$Dir\agentchi.exe" version | Out-String | Write-Host
Start-Sleep 1
& "$Dir\agentchi.exe" hooks status | Out-String | Write-Host
Start-Sleep 1

Step "2 hooks install into a throwaway file, not your real settings"
$tmp = Join-Path $env:TEMP "agentchi-smoke-settings.json"
Remove-Item $tmp -ErrorAction SilentlyContinue
& "$Dir\agentchi.exe" hooks install $tmp | Out-String | Write-Host
Start-Sleep 1
Get-Content $tmp -TotalCount 14 | Write-Host

Step "3 fake Claude session: working -> needs you -> done (watch the pet, panel and toasts)"
Send "SessionStart"; Send "UserPromptSubmit"; Start-Sleep 3
Send "Notification" ',"message":"Claude needs your permission","notification_type":"permission_prompt"'; Start-Sleep 4
Send "UserPromptSubmit"; Start-Sleep 2
Send "Stop" ',"last_assistant_message":"Done. All tests pass."'; Start-Sleep 4
Send "SessionEnd"

Step "4 token totals read from a transcript (Stop hook without python)"
$tr = Join-Path $env:TEMP "agentchi-smoke-transcript.jsonl"
'{"type":"assistant","message":{"id":"m1","model":"claude-opus-4-7","usage":{"input_tokens":1200,"output_tokens":3400,"cache_read_input_tokens":50000}}}' | Set-Content $tr
Send "UserPromptSubmit"; Start-Sleep 1
Send "Stop" (',"transcript_path":"' + ($tr -replace '\\', '\\') + '","last_assistant_message":"Tokens test"'); Start-Sleep 1
(Invoke-RestMethod "$u/api/state").sessions | ForEach-Object { "$($_.name) $($_.status) usage=" + ($_.usage | ConvertTo-Json -Compress) } | Out-String | Write-Host

Step "5 Codex relay: agentchi-hook.exe event (a Codex session should appear)"
'{"session_id":"cx1","cwd":"D:\\WS\\codexdemo","hook_event_name":"UserPromptSubmit"}' | & "$Dir\agentchi-hook.exe" event --agent codex
Start-Sleep 2

Step "6 Allow/Deny card: CLICK Allow or Deny on the pet within 100 s"
$req = '{"session_id":"cx1","cwd":"D:\\WS\\codexdemo","hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"echo hello"}}'
$ans = $req | & "$Dir\agentchi-hook.exe" permission --agent codex
Write-Host "answer from the dock: $ans"

Write-Host "`nDone. Tell Claude what you saw (pet states, toasts, the card, the printed answer)." -ForegroundColor Green
