#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
./build.sh
app=dist/Ticker.app
version=$(plutil -extract CFBundleShortVersionString raw "$app/Contents/Info.plist")
name="Ticker-$version-universal"
work=$(mktemp -d "$PWD/.build/package.XXXXXXXX")
trap 'rm -rf "$work"' EXIT

if [[ -n ${NOTARY_PROFILE:-} ]]; then
    : "${SIGN_IDENTITY:?Developer ID required for notarization}"
    ditto -c -k --keepParent "$app" "$work/submit.zip"
    xcrun notarytool submit "$work/submit.zip" --keychain-profile "$NOTARY_PROFILE" --wait
    xcrun stapler staple "$app"
fi

mkdir "$work/volume"
ditto "$app" "$work/volume/Ticker.app"
ln -s /Applications "$work/volume/Applications"
ditto -c -k --keepParent "$app" "$work/$name.zip"
hdiutil create -volname Ticker -srcfolder "$work/volume" -fs HFS+ -format UDZO "$work/$name.dmg"
if [[ -n ${NOTARY_PROFILE:-} ]]; then
    codesign --timestamp --sign "$SIGN_IDENTITY" "$work/$name.dmg"
    xcrun notarytool submit "$work/$name.dmg" --keychain-profile "$NOTARY_PROFILE" --wait
    xcrun stapler staple "$work/$name.dmg"
fi
hdiutil verify "$work/$name.dmg"
ditto -x -k "$work/$name.zip" "$work/check"
codesign --verify --strict --all-architectures "$work/check/Ticker.app"
mv "$work/$name.dmg" "$work/$name.zip" dist/
(cd dist && shasum -a 256 "$name.dmg" "$name.zip" > "$name.sha256" && shasum -a 256 -c "$name.sha256")
