# Ticker

English · [简体中文](README_CN.md) · [Website](https://paco0x.github.io/ticker/) · [Download](https://github.com/paco0x/ticker/releases/latest)

Track crypto, gold, silver, exchange rates, US and Hong Kong stocks, and mainland Chinese A-shares from the macOS menu bar or Windows taskbar.

![Ticker showing a 24-hour Bitcoin chart and sample price trends for BTC, ETH, SOL and NVDA](Assets/watchlist-en.png)

## Install

- **macOS 15+** · Open the universal DMG and drag Ticker to Applications. Supports Apple Silicon and Intel. The app is self-signed and has not been notarized by Apple. If blocked, verify the source and follow [Apple’s instructions](https://support.apple.com/en-us/102445).
- **Windows 10/11** · Run the `amd64-setup.exe` installer for Intel or AMD, or `arm64-setup.exe` for Windows on Arm. You can also extract the matching ZIP to a writable folder and run `Ticker.exe`.

## Get started

1. Right-click the menu bar or tray icon and choose **Settings**. Stocks and forex work without a key. For crypto, open **API keys** and add one or more [CoinGecko Demo or Pro keys](https://www.coingecko.com/en/api).
2. Search by name or symbol and click a row to add it. Click a watchlist row to open CoinGecko for crypto, TradingView for stocks and forex, or Eastmoney for Beijing stocks. Right-click for details or removal. In **Edit**, click a row to pin or unpin it and drag anywhere on the row to reorder. You can also sort by symbol or USD market cap. Enable **Show type column** in **Settings → Appearance** to see each instrument’s market or asset type.
3. On Windows, choose one column (two stacked prices), two columns (up to four prices), one row (two side by side), or just the tray icon. Prices follow the taskbar theme and hide temporarily if there is too little room.

In **Forex**, search for XAU/USD (spot gold) or XAG/USD (spot silver). Both show USD per troy ounce and require no API key. Ticker sends XAU or XAG to Sina Finance for the latest London [gold](https://finance.sina.com.cn/futures/quotes/XAU.shtml) or [silver](https://finance.sina.com.cn/futures/quotes/XAG.shtml) CFD session. These five-minute reference charts show the last data date in Beijing time and can differ from the spot quote. If unavailable, Ticker uses up to 24 hours of locally sampled spot prices.

Hover over a row to see the latest trading session for stocks or the last 24 hours for crypto and forex. Ticker hides charts with too few samples or no price changes.

In **Settings → Appearance**, change the gain and loss colors or enable a translucent background and drag the slider to preview it. Right-click the menu bar or tray icon to change the font size or toggle bold. Set the refresh interval in **General**.

The coin list and rankings sync weekly. If a new coin is missing, click **Sync now** beside the search field to refresh just the coin list and repeat your search.

Ticker checks GitHub for signed updates at launch and every six hours. It installs them and restarts automatically unless disabled in Settings.

## Privacy

Keys rotate between requests and stay in macOS Keychain or Windows Credential Manager. Crypto, Forex and Selected searches stay local. Stock searches and watched stock codes go to Tencent Finance. Nasdaq Trader supplies US names, and Frankfurter supplies conversion rates. Yahoo Finance receives watched Hong Kong symbols for English names and US symbols and currency pairs for intraday charts. Tencent Finance supplies mainland and Hong Kong charts. CoinGecko supplies crypto charts. [fxapi.app](https://fxapi.app/) receives watched currency pairs for previous-day comparisons. For metals, [Gold API](https://gold-api.com/) receives the selected metal codes and returns direct USD quotes. Changes use the previous UTC day reference price from fxapi.app, which may differ from the Gold API close. Quotes may be delayed.

## Build

Use Go 1.27.5 and run `go test ./...`. On macOS with Xcode Command Line Tools, run `./package.sh`. For Windows run `go run ./cmd/winbuild 0.12.1 amd64` or replace `amd64` with `arm64`. Outputs go to `dist/`.
