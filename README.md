# Ticker

English · [简体中文](README_CN.md) · [Download](https://github.com/paco0x/ticker/releases/latest)

Track crypto, exchange rates, US and Hong Kong stocks, and mainland Chinese A-shares from the macOS menu bar or Windows taskbar.

![Ticker watchlist and price displays with sample Bitcoin and Ethereum quotes](Assets/watchlist-en.png)

## Install

- **macOS 15+** · Open the universal DMG and drag Ticker to Applications. Supports Apple Silicon and Intel. The app is ad hoc signed and has not been notarized. If blocked, verify the source and follow [Apple’s instructions](https://support.apple.com/en-us/102445).
- **Windows 10/11** · Run the `amd64-setup.exe` installer for Intel or AMD, or `arm64-setup.exe` for Windows on Arm. You can also extract the matching ZIP to a writable folder and run `Ticker.exe`.

## Get started

1. Right-click the menu bar or tray icon and choose **Settings**. Stocks and forex work without a key. For crypto, add one or more [CoinGecko Demo or Pro keys](https://www.coingecko.com/en/api).
2. Search by name or symbol and click a row to add it. Click a watchlist row to open CoinGecko for crypto, TradingView for stocks and forex, or Eastmoney for Beijing stocks. Right-click for details or removal. In **Edit**, click a row to pin or unpin it and drag anywhere on the row to reorder. You can also sort by symbol or USD market cap. Enable **Show type column** in Settings to see each instrument’s market or asset type.
3. On Windows, choose one or two columns next to the tray. If space is tight, move prices outside the taskbar or show just the tray icon.

Ticker checks GitHub for signed updates at launch and every six hours. It installs them and restarts automatically unless disabled in Settings.

## Privacy

Keys rotate between requests and stay in macOS Keychain or Windows Credential Manager. Crypto, Forex and Selected searches stay local. Stock searches and watched stock codes go to Tencent Finance. Nasdaq Trader supplies US names, Yahoo Finance receives watched Hong Kong symbols for English names, and Frankfurter supplies conversion rates. [fxapi.app](https://fxapi.app/) receives watched currency pairs for previous-day comparisons. Quotes may be delayed.

## Build

Use Go 1.27.5 and run `go test ./...`. On macOS with Xcode Command Line Tools, run `./package.sh`. For Windows run `go run ./cmd/winbuild 0.9.0 amd64` or replace `amd64` with `arm64`. Outputs go to `dist/`.
