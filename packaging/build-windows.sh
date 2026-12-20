#!/bin/sh
# Cross-builds the Windows release from Linux: dist/agentchi-<version>-windows-amd64.zip and ...-setup.exe.
# Needs go and makensis (apt install nsis). No cgo: Wails on Windows is pure Go (WebView2). Usage: packaging/build-windows.sh [version]
set -eu
cd "$(dirname "$0")/.."
VERSION=${1:-$(git describe --tags --always --dirty)}
VERSION=${VERSION#v}
OUT=$PWD/dist
STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT
mkdir -p "$OUT"
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
# agentchi.exe is a GUI program (no console window); agentchi-hook.exe is a console relay for Codex hooks.
go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$VERSION" -o "$STAGE/agentchi.exe" .
go build -trimpath -ldflags "-s -w" -o "$STAGE/agentchi-hook.exe" ./cmd/agentchi-hook
cp LICENSE "$STAGE/LICENSE"
( cd "$STAGE" && rm -f "$OUT/agentchi-$VERSION-windows-amd64.zip" && zip -q "$OUT/agentchi-$VERSION-windows-amd64.zip" agentchi.exe agentchi-hook.exe LICENSE )
( cd packaging/windows && makensis -V2 -DVERSION="$VERSION" -DSRC="$STAGE" -DLICENSE="$STAGE/LICENSE" -DOUT="$OUT/agentchi-$VERSION-windows-amd64-setup.exe" installer.nsi )
ls -la "$OUT"/agentchi-"$VERSION"-windows-*
