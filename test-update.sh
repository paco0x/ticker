#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
version=0.0.1
mkdir -p .build
work=$(mktemp -d "$PWD/.build/update-test.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
app="$work/Fixture.app"
mkdir -p "$app/Contents/MacOS"
source ./update-flags.sh
go test -c -tags mygo_updates -ldflags "$flags" -o "$app/Contents/MacOS/probe" .
target=$(plutil -extract version raw dist/update-darwin-universal.json)
TICKER_UPDATE_FIXTURE="$work" TICKER_FIXTURE_ARCHIVE="dist/Ticker-$target-universal.tar.gz" "$app/Contents/MacOS/probe" -test.run '^TestInstallFixture$' -test.v
for ((i=0;i<100;i++)); do
    if [[ -e "$app/Contents/MacOS/Ticker" ]]; then break; fi
    sleep 0.1
done
codesign --verify --strict --all-architectures "$app"
[[ $(plutil -extract CFBundleShortVersionString raw "$app/Contents/Info.plist") == "$target" ]]
echo "Verified upgrade to $target"
