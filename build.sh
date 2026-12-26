#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"

# Self-signed identities are omitted by find-identity -v.
ticker_identity=67D7AB125745DBAAD509849D9FE51192D3945D50
if [[ -n ${TICKER_SIGN_KEYCHAIN:-} ]]; then
    security find-identity -p codesigning "$TICKER_SIGN_KEYCHAIN" | grep -F "$ticker_identity"
fi
version=${VERSION:-0.11.2}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Expected VERSION=x.y.z" >&2; exit 1; }
mkdir -p dist .build
work=$(mktemp -d "$PWD/.build/ticker.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
app="$work/Ticker.app"
icons="$work/Ticker.iconset"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" "$icons"
source ./update-flags.sh
for arch in arm64 amd64; do
    CGO_ENABLED=0 GOARCH="$arch" go build -trimpath -tags mygo_updates -ldflags "$flags" -o "$work/$arch" .
done
lipo -create "$work/arm64" "$work/amd64" -output "$app/Contents/MacOS/Ticker"
archs=$(lipo -archs "$app/Contents/MacOS/Ticker")
echo "Ticker: $archs"
[[ " $archs " == *" arm64 "* && " $archs " == *" x86_64 "* ]] || exit 1
for size in 16 32 128 256 512; do
    for scale in 1 2; do
        pixels=$((size * scale))
        suffix=""
        if [[ $scale == 2 ]]; then suffix="@2x"; fi
        sips -z "$pixels" "$pixels" Assets/Ticker.png \
            --out "$icons/icon_${size}x${size}${suffix}.png" >/dev/null
    done
done
iconutil -c icns "$icons" -o "$app/Contents/Resources/Ticker.icns"
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>local.paco.CoinTicker</string>
<key>CFBundleDevelopmentRegion</key><string>en</string>
<key>CFBundleLocalizations</key><array><string>en</string><string>zh-Hans</string></array>
<key>CFBundleName</key><string>Ticker</string>
<key>CFBundleExecutable</key><string>Ticker</string>
<key>CFBundleIconFile</key><string>Ticker.icns</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$version</string>
<key>CFBundleVersion</key><string>$version</string>
<key>LSMinimumSystemVersion</key><string>15.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
PLIST
plutil -lint "$app/Contents/Info.plist"
if [[ -n ${TICKER_SIGN_KEYCHAIN:-} ]]; then
    codesign --force --timestamp=none --sign "$ticker_identity" "$app"
elif [[ -n ${SIGN_IDENTITY:-} ]]; then
    codesign --force --options runtime --timestamp --sign "$SIGN_IDENTITY" "$app"
elif [[ -z ${CI:-} ]] && security find-identity -p codesigning | grep -F "$ticker_identity" >/dev/null; then
    codesign --force --timestamp=none --sign "$ticker_identity" "$app"
else
    codesign --force --sign - "$app"
fi
codesign --verify --strict --all-architectures "$app"
if [[ -n ${TICKER_SIGN_KEYCHAIN:-} ]]; then
    codesign --verify --all-architectures -R="identifier \"local.paco.CoinTicker\" and certificate leaf = H\"$ticker_identity\"" "$app"
fi
codesign -dr - "$app"
# Replace the previous bundle as a whole, without copying stale files into releases.
if [[ -e dist/Ticker.app ]]; then mv dist/Ticker.app "$work/previous.app"; fi
mv "$app" dist/Ticker.app
