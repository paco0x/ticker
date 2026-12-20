#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
: "${TICKER_UPDATE_KEY:?Set the update signing key}"
app=dist/Ticker.app
codesign --verify --strict --all-architectures "$app"
version=$(plutil -extract CFBundleShortVersionString raw "$app/Contents/Info.plist")
[[ -z ${GITHUB_REF_NAME:-} || $GITHUB_REF_NAME == "v$version" ]] || exit 1
COPYFILE_DISABLE=1 tar -czf "dist/Ticker-$version-universal.tar.gz" -C dist Ticker.app
go run ./cmd/release "$version"
