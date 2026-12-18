#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export CLANG_MODULE_CACHE_PATH="$PWD/.build/ModulesCache"
swift build -c release --disable-sandbox
app=dist/Ticker.app
mkdir -p "$app/Contents/MacOS"
cp .build/release/Ticker "$app/Contents/MacOS/Ticker.new"
mv -f "$app/Contents/MacOS/Ticker.new" "$app/Contents/MacOS/Ticker"
cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>local.paco.CoinTicker</string>
<key>CFBundleName</key><string>Ticker</string>
<key>CFBundleExecutable</key><string>Ticker</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>0.4.4</string>
<key>CFBundleVersion</key><string>9</string>
<key>LSMinimumSystemVersion</key><string>15.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$app"
codesign --verify --strict "$app"
