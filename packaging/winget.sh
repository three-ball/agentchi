#!/bin/sh
# Writes the winget manifests for a published release: packaging/winget.sh <version> <path to the setup.exe of that release>
# The setup.exe must be the very file attached to the GitHub release v<version>, because winget checks its SHA256.
set -eu
cd "$(dirname "$0")/.."
VERSION=${1:?version, e.g. 0.11.0}
SETUP=${2:?path to agentchi-<version>-windows-amd64-setup.exe}
SHA=$(sha256sum "$SETUP" | cut -d' ' -f1 | tr a-f A-F)
ID=three-ball.Agentchi
DIR=dist/winget/manifests/t/three-ball/Agentchi/$VERSION
REPO=https://github.com/three-ball/agentchi
mkdir -p "$DIR"
cat > "$DIR/$ID.yaml" <<EOT
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.version.1.12.0.schema.json
PackageIdentifier: $ID
PackageVersion: $VERSION
DefaultLocale: en-US
ManifestType: version
ManifestVersion: 1.12.0
EOT
cat > "$DIR/$ID.installer.yaml" <<EOT
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.installer.1.12.0.schema.json
PackageIdentifier: $ID
PackageVersion: $VERSION
InstallerType: nullsoft
Scope: user
UpgradeBehavior: install
ProductCode: Agentchi
Installers:
- Architecture: x64
  InstallerUrl: $REPO/releases/download/v$VERSION/agentchi-$VERSION-windows-amd64-setup.exe
  InstallerSha256: $SHA
ManifestType: installer
ManifestVersion: 1.12.0
EOT
cat > "$DIR/$ID.locale.en-US.yaml" <<EOT
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.defaultLocale.1.12.0.schema.json
PackageIdentifier: $ID
PackageVersion: $VERSION
PackageLocale: en-US
Publisher: three-ball
PublisherUrl: https://github.com/three-ball
PackageName: Agentchi
PackageUrl: $REPO
License: MIT
LicenseUrl: $REPO/blob/master/LICENSE
ShortDescription: A tiny pet that shows what your AI coding agents are doing.
Moniker: agentchi
Tags:
- ai
- claude
- codex
- desktop-pet
ManifestType: defaultLocale
ManifestVersion: 1.12.0
EOT
echo "$DIR"
