#!/usr/bin/env bash
# Add .deb files to a static apt repository and (re)sign it.
# Usage: scripts/apt-repo.sh SITE_DIR DEB [DEB...]
# Env:   GPG_KEY_ID  key to sign with (required)
#        GPG_PASSPHRASE  optional passphrase of that key
#        KEEP  how many newest .deb per package to keep (default 10)
set -euo pipefail

site=${1:?site dir}; shift
[ "$#" -gt 0 ] || { echo "no .deb given" >&2; exit 2; }
: "${GPG_KEY_ID:?GPG_KEY_ID not set}"
keep=${KEEP:-10}
suite=stable comp=main arch=amd64

gpg_sign=(gpg --batch --yes --pinentry-mode loopback --local-user "$GPG_KEY_ID")
[ -n "${GPG_PASSPHRASE:-}" ] && gpg_sign+=(--passphrase "$GPG_PASSPHRASE")

mkdir -p "$site/pool/$comp"
for deb in "$@"; do
  cp -f "$deb" "$site/pool/$comp/"
done

# prune old versions (newest first by version sort)
cd "$site"
for pkg in $(ls pool/$comp | sed -E 's/_.*//' | sort -u); do
  ls pool/$comp/${pkg}_*.deb | sort -V | head -n -"$keep" | xargs -r rm -f
done

bindir=dists/$suite/$comp/binary-$arch
mkdir -p "$bindir"
dpkg-scanpackages --arch "$arch" pool/$comp /dev/null > "$bindir/Packages"
gzip -9nkf "$bindir/Packages"

# Release file
{
  echo "Origin: Agentchi"
  echo "Label: Agentchi"
  echo "Suite: $suite"
  echo "Codename: $suite"
  echo "Architectures: $arch"
  echo "Components: $comp"
  echo "Date: $(LC_ALL=C date -u '+%a, %d %b %Y %H:%M:%S UTC')"
  for algo in md5sum sha256sum; do
    case $algo in md5sum) echo "MD5Sum:";; sha256sum) echo "SHA256:";; esac
    for f in $comp/binary-$arch/Packages $comp/binary-$arch/Packages.gz; do
      p=dists/$suite/$f
      printf ' %s %16d %s\n' "$($algo "$p" | cut -d' ' -f1)" "$(stat -c %s "$p")" "$f"
    done
  done
} > dists/$suite/Release

"${gpg_sign[@]}" --clearsign -o dists/$suite/InRelease dists/$suite/Release
"${gpg_sign[@]}" --armor --detach-sign -o dists/$suite/Release.gpg dists/$suite/Release

# public key for users (binary, for signed-by=)
gpg --batch --yes --export "$GPG_KEY_ID" > agentchi.gpg
touch .nojekyll
echo "apt repo updated: $(ls pool/$comp | wc -l) package file(s)"
