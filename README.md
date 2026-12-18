<img src="Assets/Ticker.png" width="112" alt="Ticker">

# Ticker

English · [简体中文](README_CN.md)

Track stocks and cryptocurrencies in the macOS menu bar. Requires macOS 15 or later on Apple Silicon or Intel.

## Install

Download the DMG from [Releases](https://github.com/paco0x/ticker/releases/latest), open it, and drag Ticker into Applications. If you prefer the ZIP, unzip it and move Ticker.app into Applications. Launch Ticker from there and look for it in the menu bar.

This build is ad hoc signed and has not been notarized by Apple. If macOS blocks the first launch, verify the download source before following [Apple's instructions for opening an app](https://support.apple.com/en-us/102445).

To verify the downloads, save all three files in one folder and run `shasum -a 256 -c Ticker-*.sha256` from that folder.

## Get started

- Click Ticker to open your watchlist. Click again, click outside, or press Esc to close it. Right-click or Control-click Ticker for settings, refresh, display options, and Quit.
- In **Settings → Language**, choose **System Default**, **English**, or **简体中文**. System Default uses Simplified Chinese when your primary language is Chinese and English otherwise.
- **Stocks** need no API key. Try AAPL, BRK.B, 00700, 600519, 000001, or 920001. Filter by US stocks, Hong Kong stocks, mainland Chinese A-shares, or crypto.
- **Crypto** requires a [CoinGecko API key](https://www.coingecko.com/en/api). Open **Settings → Manage Keys** to add Demo or Pro keys in any combination. Ticker stores them in macOS Keychain and rotates through them on successive requests. Use the eye button to reveal a key.
- Search by name, symbol, or CoinGecko ID. Exact symbol matches appear first. Click a name or checkbox to add it to the watchlist. Stocks and tokens with the same symbol are separate entries.

## Customize the menu bar

Click a watchlist entry to pin or unpin it in the menu bar. Drag the handle to reorder both lists. Right-click an entry to check its market cap or remove it from both lists.

**Sort** can order symbols alphabetically, rank stocks and tokens together by USD market cap, or follow the order in Settings. Missing market caps come last. Dragging switches back to manual order. Settings defaults to market cap and also offers 24-hour crypto volume and alphabetical order.

Settings also controls launch at login, refresh interval, font size, bold text, and symbol abbreviations. Hong Kong stocks can show a short label such as LI for 02015. The original code is still used for quotes.

## Data and privacy

Prices refresh every five minutes by default. Crypto prices are in USD with 24-hour changes. Stocks show local prices and changes since the previous close. Hover over a stock to see the quote time. A dash indicates a missing quote.

- [CoinGecko](https://docs.coingecko.com/reference/coins-list) supplies the crypto catalog, rankings, and [prices](https://docs.coingecko.com/reference/simple-price). Market cap rankings are cached for seven days and volume rankings for one day.
- Crypto-only and Selected searches stay on your Mac. Other searches send the query to Tencent Finance after a 300 ms pause or when you press Return. Ticker sends watched stock codes for quotes. Tencent's public search and quote endpoints (smartbox.gtimg.cn and qt.gtimg.cn) may change or return delayed or incomplete data. Redistribution rights have not been verified.
- US names come from the [Nasdaq Trader symbol directory](https://www.nasdaqtrader.com/Trader.aspx?id=SymbolDirDefs), cached for one day, with Tencent English names or symbols as fallbacks.
- For non-USD stocks, Ticker checks [Frankfurter](https://frankfurter.dev/v1/) every six hours for daily HKD and CNY reference rates. Cached rates are used if a request fails. Conversion applies only to market caps.

## Build and release

With Xcode 16 or later installed, run these commands from the project root.

```sh
swift test
./build.sh       # dist/Ticker.app
./package.sh     # Also creates a DMG, ZIP, and SHA-256 file
```

The build generates a multi-resolution icon from `Assets/Ticker.png`. Ad hoc signing is the default, so macOS may ask for Keychain access again after an update. To sign and notarize a local package, set `SIGN_IDENTITY` to your Developer ID Application identity and `NOTARY_PROFILE` to your saved notarytool profile.

GitHub Actions tests and builds pushes and pull requests to `main`. To publish a release, tag a commit that passed CI. The tag determines the package version.

```sh
git tag v0.5.1
git push origin v0.5.1
```
