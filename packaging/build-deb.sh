#!/bin/sh
# Builds dist/agentchi_<version>_amd64.deb with dpkg-deb. Usage: packaging/build-deb.sh [version]
# The version defaults to `git describe`; a leading "v" is dropped.
set -eu
cd "$(dirname "$0")/.."
VERSION=${1:-$(git describe --tags --always --dirty)}
VERSION=${VERSION#v}
case $VERSION in [0-9]*) ;; *) VERSION="0~$VERSION" ;; esac # dpkg wants a leading digit
ARCH=amd64
ROOT=$(mktemp -d)
trap 'rm -rf "$ROOT"' EXIT

CGO_ENABLED=1 go build -tags gtk3 -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$ROOT/usr/bin/agentchi" .

install -Dm644 packaging/agentchi.desktop "$ROOT/usr/share/applications/agentchi.desktop"
for s in 32 48 64 128 256 512; do
  install -Dm644 "packaging/icons/app_$s.png" "$ROOT/usr/share/icons/hicolor/${s}x${s}/apps/agentchi.png"
done
D="$ROOT/usr/share/doc/agentchi"
install -Dm644 LICENSE "$D/LICENSE"
install -Dm644 frontend/assets/LICENSE-ART.txt "$D/LICENSE-ART.txt"
install -Dm644 frontend/assets/fonts/OFL.txt "$D/OFL.txt"
cat > "$D/copyright" <<'EOT'
Files: *
Copyright: 2026 Agentchi contributors
License: MIT (see LICENSE)

Files: frontend/assets/* (pet art, UI kit)
License: CC0-1.0 (see LICENSE-ART.txt)

Files: frontend/assets/fonts/*
License: OFL-1.1 (see OFL.txt)
EOT

mkdir -p "$ROOT/DEBIAN"
cat > "$ROOT/DEBIAN/control" <<EOT
Package: agentchi
Version: $VERSION
Architecture: $ARCH
Maintainer: three-ball <noreply@users.noreply.github.com>
Section: utils
Priority: optional
Homepage: https://github.com/three-ball/agentchi
Depends: libgtk-3-0, libwebkit2gtk-4.1-0
Recommends: libnotify-bin, openssh-client
Installed-Size: $(du -sk "$ROOT/usr" | cut -f1)
Description: Floating pet that shows what your AI coding agents are doing
 Always-on-top pixel pet for Linux (X11). Shows the status of Claude Code
 sessions, local or on remote servers over an SSH reverse tunnel, with toasts
 and desktop notifications.
 To start it with your session, run:
 cp /usr/share/applications/agentchi.desktop ~/.config/autostart/
EOT

find "$ROOT" -type d -exec chmod 755 {} +
chmod 644 "$D/copyright"

mkdir -p dist
OUT="dist/agentchi_${VERSION}_$ARCH.deb"
dpkg-deb --root-owner-group --build "$ROOT" "$OUT" >/dev/null
echo "$OUT"
