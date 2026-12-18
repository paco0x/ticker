#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export CLANG_MODULE_CACHE_PATH="$PWD/.build/ModulesCache"
swift build -c release --disable-sandbox
app=dist/CoinTicker.app
mkdir -p "$app/Contents/MacOS"
cp .build/release/CoinTicker "$app/Contents/MacOS/CoinTicker.new"
mv -f "$app/Contents/MacOS/CoinTicker.new" "$app/Contents/MacOS/CoinTicker"
cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>local.paco.CoinTicker</string>
<key>CFBundleName</key><string>CoinTicker</string>
<key>CFBundleExecutable</key><string>CoinTicker</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>0.4.4</string>
<key>CFBundleVersion</key><string>9</string>
<key>LSMinimumSystemVersion</key><string>15.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$app"
codesign --verify --strict "$app"
