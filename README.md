<img src="Assets/Ticker.png" width="112" alt="Ticker">

# Ticker

English · [简体中文](README_CN.md)

Track crypto, forex, US stocks, Hong Kong stocks, and mainland Chinese A-shares in your Mac’s menu bar. Requires macOS 15 or later on Apple Silicon or Intel.

## Install

[Download the latest release](https://github.com/paco0x/ticker/releases/latest). Open the DMG, drag Ticker to Applications, and launch it from there.

Ticker is ad hoc signed and has not been notarized by Apple. If macOS blocks it, verify the download source before following [Apple’s instructions](https://support.apple.com/en-us/102445).

## Get started

1. Right-click Ticker in the menu bar and open **Settings**. Stocks and forex need no key. For crypto, add one or more [CoinGecko Demo or Pro keys](https://www.coingecko.com/en/api) in Settings.
2. Search by name or symbol and check items to add them. Choose **Forex** to browse 23 pairs, including USD/CNY and USD/CNH.
3. Click Ticker to open the watchlist. Click an item to pin or unpin it in the menu bar. Drag to reorder, or sort by symbol or USD market cap.

Settings also controls refresh frequency, appearance, and launch at login. The interface follows your system language by default. You can choose English or Simplified Chinese in Settings.

Ticker checks GitHub for stable releases on launch and every six hours. It verifies the update signature, installs the update, and restarts. Disable automatic installation or choose **Check & install** in Settings. Updates require write access to the parent folder.

## Data and privacy

Keys stay in macOS Keychain and rotate between CoinGecko requests. Searches under Crypto, Forex, and Selected stay local. Stock searches (including searches under All) and watched stock codes go to Tencent Finance. Stock quotes may be delayed. Nasdaq Trader supplies US stock names, Yahoo Finance receives watched Hong Kong symbols for English issuer names, and Frankfurter provides exchange rates for market caps.

[fxapi.app](https://fxapi.app/) supplies exchange rates and receives the pairs you follow for historical comparisons. Rates may be delayed. Changes are relative to the previous UTC day.

## Build

Install Go 1.27.5 and Xcode Command Line Tools. Run `go test ./...` and `./build.sh` to create `dist/Ticker.app`. Run `./package.sh` for the DMG, ZIP, and SHA-256 checksums.
