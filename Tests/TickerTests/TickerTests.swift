import Foundation
import Testing
@testable import Ticker

@Test func accounts() {
    for plan in Plan.allCases {
        let request = Gecko.shared.request(Account(plan: plan, key: "secret"))
        let host = plan == .demo ? "api" : "pro-api"
        #expect(request.url?.absoluteString == "https://\(host).coingecko.com/api/v3/coins/list")
        #expect(request.value(forHTTPHeaderField: plan == .demo ? "x-cg-demo-api-key" : "x-cg-pro-api-key") == "secret")
    }
}

@Test func selectionControlsMenuAndPins() {
    var choices = Choices()
    choices.toggleBar("solana")
    #expect(choices.bar == ["bitcoin"])
    choices.select("solana", enabled: true)
    choices.select("solana", enabled: true)
    #expect(choices.menu == ["bitcoin", "ethereum", "solana"])
    #expect(choices.bar == ["bitcoin"])
    choices.toggleBar("solana")
    #expect(choices.bar == ["bitcoin", "solana"])
    choices.select("solana", enabled: false)
    #expect(choices.bar == ["bitcoin"])
    #expect(choices.menu == ["bitcoin", "ethereum"])
}

@Test func migrateLegacyChoices() throws {
    let data = Data(#"{"bar":["bitcoin","ethereum"],"menu":["pendle","ethereum"],"seconds":30}"#.utf8)
    let saved = try JSONDecoder().decode(Choices.self, from: data)
    #expect(saved.seconds == 30)
    #expect(saved.bar == ["bitcoin", "ethereum"])
    #expect(saved.menu == ["pendle", "ethereum", "bitcoin"])
    let restored = try JSONDecoder().decode(Choices.self, from: JSONEncoder().encode(saved))
    #expect(restored.menu == saved.menu)
    #expect(restored.bar == saved.bar)
}

@Test func quotes() throws {
    let req = Gecko.shared.request(Account(plan: .demo, key: "secret"), ids: Choices().menu)
    #expect(req.url?.path == "/api/v3/simple/price")
    #expect(req.url?.query?.contains("ids=bitcoin,ethereum") == true)
    #expect(req.url?.query?.contains("include_24hr_change=true") == true)
    let data = Data(#"{"bitcoin":{"usd":12345.67,"usd_24h_change":null},"ethereum":{}}"#.utf8)
    let result = try JSONDecoder().decode([String: Quote].self, from: data)
    #expect(price(result["bitcoin"]?.value) == "$12,345.67")
    #expect(price(result["ethereum"]?.value) == "—")
    #expect(price(0.00000012) == "$0.00000012")
    #expect(price(0) == "$0.00")
}

@Test func tickerSearchPriority() {
    let coins = [
        Coin(id: "vault", symbol: "pwbtc", name: "MEV Capital Pendle WBTC"),
        Coin(id: "mpendle", symbol: "mPENDLE", name: "mPendle"),
        Coin(id: "pendle", symbol: "PENDLE", name: "Pendle"),
        Coin(id: "pendle-usdc", symbol: "pendleUSDC", name: "Pendle Ecosystem USDC"),
        Coin(id: "pendle-pool", symbol: "pool", name: "Pool"),
        Coin(id: "another", symbol: "pendle", name: "Another"),
        Coin.defaults[0]
    ]
    #expect(Coin.search("  PeNdLe ", in: coins).map(\.id) ==
            ["pendle", "another", "pendle-usdc", "mpendle", "vault", "pendle-pool"])
    #expect(Coin.search(" ", in: coins).map(\.id) == coins.map(\.id))
}

@Test func menuToggleKeepsWatchlist() {
    var choices = Choices()
    let original = choices.menu
    choices.toggleBar("ethereum")
    #expect(choices.bar == original)
    choices.toggleBar("bitcoin")
    choices.toggleBar("ethereum")
    #expect(choices.bar.isEmpty)
    #expect(choices.menu == original)
}

@Test func compactStatus() throws {
    #expect(Coin.defaults.map(SymbolStyle.short.label) == ["₿", "Ξ"])
    #expect(Coin.defaults.map(SymbolStyle.initial.label) == ["B", "E"])
    #expect(Coin.defaults.map(SymbolStyle.ticker.label) == ["BTC", "ETH"])
    #expect(compactPrice(44578.95) == "44,579")
    #expect(compactPrice(1440) == "1,440")
    #expect(compactPrice(0.85995) == "0.860")
    #expect(compactPrice(0.00000012) == "0.000000120")
    #expect(compactPrice(nil) == "—")
    let saved = Appearance(style: .initial, size: 12, bold: true)
    let restored = try JSONDecoder().decode(Appearance.self, from: JSONEncoder().encode(saved))
    #expect(restored.style == .initial && restored.bold && restored.size == 12)
}

@Test func shortSymbolFallback() {
    let coins = [Coin(id: "solana", symbol: "sol", name: "Solana"),
                 Coin(id: "pendle", symbol: "pendle", name: "Pendle")]
    #expect(coins.map(SymbolStyle.short.label) == ["S", "P"])
    #expect(coins.map(SymbolStyle.ticker.label) == ["SOL", "PENDLE"])
}

@Test func marketOrderAndSearch() async throws {
    let request = Gecko.shared.markets(Account(plan: .demo, key: "test"), page: 2)
    #expect(request.url?.path == "/api/v3/coins/markets")
    #expect(request.url?.query?.contains("order=market_cap_desc") == true)
    #expect(request.url?.query?.contains("page=2") == true)
    #expect(request.value(forHTTPHeaderField: "x-cg-demo-api-key") == "test")
    var snapshot = Rankings()
    let rows = Data(#"[{"id":"ethereum","market_cap_rank":2},{"id":"bitcoin","market_cap_rank":1},{"id":"other","market_cap_rank":null}]"#.utf8)
    snapshot.append(try JSONDecoder().decode([MarketRow].self, from: rows))
    #expect(snapshot.complete && snapshot.nextPage == 2)
    let coins = [Coin(id: "other", symbol: "bt", name: "Other")] + Coin.defaults.reversed()
    let ordered = snapshot.ordered(coins)
    #expect(ordered.map(\.id) == ["bitcoin", "ethereum", "other"])
    let results = try await CatalogSearch().results("bt", coins: ordered)
    #expect(results.map(\.id) == ["other", "bitcoin"])
}

@Test func volumeOrderAndSymbolSort() async throws {
    let request = Gecko.shared.markets(Account(plan: .demo, key: "test"), page: 1, order: .volume)
    #expect(request.url?.query?.contains("order=volume_desc") == true)
    #expect(CoinOrder.volume.cache != CoinOrder.market.cache)
    let rows = Data(#"[{"id":"ethereum","market_cap_rank":2,"total_volume":230},{"id":"bitcoin","market_cap_rank":1,"total_volume":123},{"id":"aa","total_volume":null}]"#.utf8)
    let decoded = try JSONDecoder().decode([MarketRow].self, from: rows)
    var snapshot = Rankings()
    snapshot.append(decoded, order: .volume)
    let coins = [Coin(id: "aa", symbol: "aA", name: "Zeta")] + Coin.defaults
    #expect(snapshot.ordered(coins, by: .volume).map(\.id) == ["ethereum", "bitcoin", "aa"])
    let worker = CatalogSearch()
    let first = try await worker.filter("", coins: coins, order: .volume, rankings: snapshot, catalogRevision: 1)
    #expect(first.first?.id == "ethereum")
    let second = try await worker.filter("", coins: coins, order: .symbol, rankings: snapshot, catalogRevision: 2)
    #expect(second.map(\.id) == ["aa", "bitcoin", "ethereum"])
    let selected = try await worker.filter("", coins: Coin.defaults, order: .volume, rankings: snapshot, catalogRevision: nil)
    #expect(selected.map(\.id) == ["ethereum", "bitcoin"])
}

@Test func stockSearch() throws {
    let text = #"v_hint="sh~000001~Index~x~ZS^sz~000001~\u5e73\u5b89~payh~GP-A^hk~00700~Tencent~tx~GP^us~aapl.oq~Apple~pg~GP^us~brk.b.n~Berkshire~x~GP^us~aapl.oq~Apple~pg~GP";"#
    let stocks = try Stocks.hints(text)
    #expect(stocks.map(\.id) == ["stock:sz000001", "stock:hk00700", "stock:usAAPL", "stock:usBRK.B"])
    #expect(stocks.map(\.currency) == ["¥", "HK$", "$", "$"])
    #expect(stocks[0].name == "平安")
    #expect(stocks[2].exchange == .nasdaq)
    #expect(stocks[3].exchange == .nyse)
    #expect(try Stocks.hints(#"v_hint="N";"#).isEmpty)
    let local = [Coin(id: "token", symbol: "aapl", name: "Token"), Coin.defaults[0]]
    let combined = Coin.combined(local: local, remote: stocks, query: "aapl")
    #expect(combined.prefix(2).map(\.id) == ["token", "stock:usAAPL"])
}

@Test func stockPrices() throws {
    var fields = Array(repeating: "", count: 46)
    fields[3] = "123.45"
    fields[30] = "20261217151100"
    fields[32] = "-0.42"
    fields[45] = "2300"
    let line = fields.joined(separator: "~")
    let data = Stocks.parse("v_hk00700=\"\(line)\";\nv_sh600519=\"\(line)\";v_pv_none_match=\"1\";")
    #expect(data.count == 2)
    let quote = try #require(data["stock:hk00700"])
    #expect(quote.change == -0.42 && quote.capitalization == 230_000_000_000)
    #expect(Exchange.hk.stock("00700", name: "腾讯").display(quote) == "HK$123.45")
    #expect(Exchange.sh.stock("600519", name: "茅台").display(quote) == "¥123.45")
}

@Test func manualOrderAndStockPersistence() throws {
    let apple = Exchange.nasdaq.stock("AAPL", name: "苹果")
    var choices = Choices()
    choices.select(apple, enabled: true)
    choices.toggleBar(apple.id)
    _ = choices.move(apple.id, to: "bitcoin", displayed: choices.menu)
    #expect(choices.menu == [apple.id, "bitcoin", "ethereum"])
    _ = choices.move("bitcoin", to: "ethereum", displayed: choices.menu)
    let saved = try JSONDecoder().decode(Choices.self, from: JSONEncoder().encode(choices))
    #expect(saved.customOrder)
    #expect(saved.stocks[apple.id]?.name == "苹果")
    let list = [apple, Coin.defaults[1], Coin.defaults[0]]
    #expect(saved.menu == list.map(\.id))
    #expect(saved.pinned(in: list).map(\.id) == [apple.id, "bitcoin"])
    #expect(Rankings().menuOrder(list, mode: .symbol, quotes: [:]).map(\.symbol) == ["AAPL", "btc", "eth"])
    choices.select(apple, enabled: false)
    #expect(choices.stocks.isEmpty && !choices.bar.contains(apple.id))
}

@Test func sourceFilteringAndRemoval() {
    let token = Coin(id: "nvda-token", symbol: "NVDA", name: "Robinhood")
    let stock = Exchange.nasdaq.stock("NVDA", name: "英伟达")
    let items = [token, stock, Exchange.nyse.stock("BABA", name: "Alibaba"),
                 Exchange.us.stock("XYZ", name: "Other"), Exchange.hk.stock("00700", name: "腾讯"),
                 Exchange.sh.stock("600519", name: "茅台"), Exchange.sz.stock("000001", name: "平安"),
                 Exchange.bj.stock("920001", name: "纬达")]
    #expect(items.filter(SearchSource.all.includes).count == 8)
    #expect(items.filter(SearchSource.crypto.includes).map(\.id) == [token.id])
    #expect(items.filter(SearchSource.us.includes).map(\.symbol) == ["NVDA", "BABA", "XYZ"])
    #expect(items.filter(SearchSource.hk.includes).map(\.symbol) == ["00700"])
    #expect(items.filter(SearchSource.mainland.includes).count == 3)
    #expect(SearchSource.crypto.stockQuery("NVDA", selectedOnly: false).isEmpty)
    #expect(SearchSource.all.stockQuery("NVDA", selectedOnly: true).isEmpty)
    #expect(SearchSource.us.stockQuery(" NVDA ", selectedOnly: false) == "NVDA")
    var choices = Choices()
    for item in [token, stock] {
        choices.select(item, enabled: true)
        choices.toggleBar(item.id)
    }
    choices.select(stock, enabled: false)
    #expect(choices.menu.contains(token.id) && choices.bar.contains(token.id))
    #expect(!choices.menu.contains(stock.id) && !choices.bar.contains(stock.id))
    #expect(choices.stocks[stock.id] == nil)
}

@Test func officialUSNamesAndAliases() {
    let names = USNames.parse("Symbol|Security Name|Market Category|Test Issue\r\nNVDA|NVIDIA Corporation - Common Stock|Q|N\r\nTEST|Test|Q|Y", nasdaq: true)
    #expect(names == ["NVDA": "NVIDIA Corporation"])
    let other = USNames.parse("ACT Symbol|Security Name|Exchange|CQS Symbol|ETF|Round Lot Size|Test Issue|NASDAQ Symbol\nBRK.B|Berkshire Hathaway Inc. New Common Stock|N|BRK.B|N|40|N|BRK.B", nasdaq: false)
    #expect(other["BRK.B"] == "Berkshire Hathaway Inc. New")
    let old = Exchange.nasdaq.stock("NVDA", name: "英伟达")
    let item = old.named(using: names, fallback: "Nvidia Corporation")
    #expect(item.name == "NVIDIA Corporation" && item.id == old.id)
    #expect(Coin.search("英伟达", in: [item]).first?.id == old.id)
    #expect(old.named(using: [:], fallback: "Nvidia Corporation").name == "Nvidia Corporation")
    #expect(Exchange.hk.stock("00700", name: "腾讯控股").named(using: names).name == "腾讯控股")
}

@Test func hkDisplayKeepsMarketIdentity() {
    let hk = Exchange.hk.stock("02015", name: "理想汽车 w")
    let us = Exchange.nasdaq.stock("LI", name: "Li Auto Inc.")
    #expect(hk.displaySymbol == "LI")
    #expect(hk.rowName.contains("02015"))
    #expect(hk.id == "stock:hk02015" && hk.symbol == "02015")
    #expect(hk.currency == "HK$" && us.currency == "$")
    #expect(SymbolStyle.short.label(for: hk) == "LI")
    #expect(Exchange.hk.stock("00005", name: "汇丰控股").hkSymbol(in: .chinese) == "汇丰控股")
    for term in ["LI", "li", "02015", "理想"] {
        #expect(Coin.search(term, in: [hk]).first?.id == hk.id)
    }
    var choices = Choices()
    choices.select(hk, enabled: true)
    choices.select(us, enabled: true)
    choices.select(us, enabled: false)
    #expect(choices.stocks[hk.id]?.displaySymbol == "LI")
}

@Test func mixedUSDCapitalization() throws {
    let request = Gecko.shared.request(Account(plan: .demo, key: "test"), ids: ["bitcoin"])
    #expect(request.url?.query?.contains("include_market_cap=true") == true)
    let data = Data(#"{"bitcoin":{"usd_market_cap":894669267752.6929},"ethereum":{"usd_market_cap":176113873691.58948},"pendle":{"usd_market_cap":148291231.93900874}}"#.utf8)
    var quotes = try JSONDecoder().decode([String: Quote].self, from: data)
    let rates = try JSONDecoder().decode(ExchangeRates.self, from: Data(#"{"base":"USD","date":"2026-12-17","rates":{"CNY":6.7051,"HKD":7.8334}}"#.utf8))
    let nvda = Exchange.nasdaq.stock("NVDA", name: "NVIDIA")
    let li = Exchange.hk.stock("02015", name: "理想汽车")
    let moutai = Exchange.sh.stock("600519", name: "贵州茅台")
    let pendle = Coin(id: "pendle", symbol: "pendle", name: "Pendle")
    let missing = Coin(id: "unknown", symbol: "?", name: "Missing")
    let rows = [("usNVDA", "33064.80000"), ("hk02015", "860.8347"), ("sh600519", "18956.74")]
    for (code, total) in rows {
        var fields = Array(repeating: "", count: 46)
        fields[3] = "1"
        fields[45] = total
        quotes.merge(Stocks.parse("v_\(code)=\"\(fields.joined(separator: "~"))\";")) { _, new in new }
    }
    let list = [missing, pendle, li, nvda, moutai] + Coin.defaults
    let sorted = Rankings().menuOrder(list, mode: .market, quotes: quotes, rates: rates)
    #expect(sorted.map(\.id) == [nvda.id, "bitcoin", moutai.id, "ethereum", li.id, pendle.id, missing.id])
    #expect(li.marketCapUSD(quotes[li.id], rates: .empty) == nil)
    #expect(rates.usd(0, currency: "USD") == nil)
    #expect(rates.usd(1, currency: "EUR") == nil)
    #expect(rates.usd(7.8334, currency: "HKD") == 1)
    #expect(Exchange.hk.stock("80700", name: "腾讯").currencyCode == "CNY")
}

@Test func persistentMenuOrder() throws {
    var choices = Choices()
    choices.sortByMarketCap()
    let saved = try JSONDecoder().decode(Choices.self, from: JSONEncoder().encode(choices))
    #expect(saved.byMarketCap && !saved.customOrder)
    choices.arrange(["ethereum", "bitcoin"])
    #expect(choices.customOrder && !choices.byMarketCap)
    choices.followCatalog()
    #expect(!choices.customOrder && !choices.byMarketCap)
}

@Test func multipleKeysRoundRobin() async throws {
    let accounts = [Account(plan: .demo, key: "demo-first"), Account(plan: .demo, key: "demo-second"),
                    Account(plan: .pro, key: "pro-third")]
    #expect(try Vault.decode(JSONEncoder().encode(accounts[0])) == [accounts[0]])
    #expect(try Vault.decode(JSONEncoder().encode(accounts)) == accounts)
    #expect(KeyRotation([]) == nil)
    let rotation = try #require(KeyRotation(accounts))
    for expected in accounts + accounts {
        let actual = try await rotation.next()
        #expect(actual == expected)
        let req = Gecko.shared.request(actual, ids: ["bitcoin"])
        #expect(req.value(forHTTPHeaderField: expected.plan == .pro ? "x-cg-pro-api-key" : "x-cg-demo-api-key") == expected.key)
        #expect(!actual.masked.contains(actual.key))
    }
    let concurrent = try #require(KeyRotation(accounts))
    let counts = try await withThrowingTaskGroup(of: String.self) { group in
        for _ in 0..<60 { group.addTask { try await concurrent.next().key } }
        var counts = [String: Int]()
        for try await key in group { counts[key, default: 0] += 1 }
        return counts
    }
    #expect(accounts.allSatisfy { counts[$0.key] == 20 })
}

@Test func panelPlacementOnSecondaryDisplay() {
    let visible = CGRect(x: -1600, y: 20, width: 1600, height: 940)
    let anchor = CGRect(x: -160, y: 960, width: 130, height: 25)
    let frame = CGRect(x: -270, y: 570, width: 456, height: 510)
    let origin = PanelPlacement.origin(frame: frame, anchor: anchor, visible: visible)
    #expect(origin == CGPoint(x: -456, y: 450))
    let normal = CGRect(x: -620, y: 450, width: 456, height: 510)
    #expect(PanelPlacement.origin(frame: normal, anchor: anchor, visible: visible) == normal.origin)
}

@Test func statusButtonActions() {
    #expect(StatusClick.action(secondary: false, shown: false) == .open)
    #expect(StatusClick.action(secondary: false, shown: true) == .close)
    #expect(StatusClick.action(secondary: true, shown: false) == .shortcuts)
    #expect(StatusClick.action(secondary: true, shown: true) == .shortcuts)
}

@Test func languageSelection() {
    #expect(AppLanguage.system.resolve(["zh-Hant-HK"]) == .chinese)
    #expect(AppLanguage.system.resolve(["zh-Hans-CN"]) == .chinese)
    #expect(AppLanguage.system.resolve(["en-GB"]) == .english)
    #expect(AppLanguage.system.resolve(["de-DE"]) == .english)
    #expect(AppLanguage.system.resolve([]) == .english)
    #expect(AppLanguage.chinese.resolve(["en-US"]) == .chinese)
    #expect(AppLanguage.english.resolve(["zh-CN"]) == .english)
}

@Test func localizedStocks() {
    let hk = Exchange.hk.stock("00700", name: "腾讯控股")
    #expect(hk.displayName(in: .english) == "Tencent")
    #expect(hk.hkSymbol(in: .chinese) == "腾讯")
    #expect(hk.hkSymbol(in: .english) == "Tencent")
    #expect(Coin.search("腾讯", in: [hk]).first?.id == hk.id)
    let stock = Exchange.sh.stock("600519", name: "贵州茅台")
    #expect(stock.displayName(in: .english).hasPrefix("Gui"))
    #expect(stock.displayName(in: .chinese) == stock.name)
}

@Test func languagePersistence() {
    let key = UUID().uuidString
    defer { UserDefaults.standard.removeObject(forKey: key) }
    let settings = LanguageSettings(key: key)
    #expect(settings.preference == .system)
    settings.preference = .chinese
    #expect(LanguageSettings(key: key).resolved.text("Settings", "设置") == "设置")
    settings.preference = .english
    #expect(LanguageSettings(key: key).resolved.text("Settings", "设置") == "Settings")
    settings.preference = .system
    #expect(LanguageSettings(key: key).preference == .system)
}

@Test func watchlistUsesHalfOfActiveDisplay() {
    #expect(PanelPlacement.listHeight(count: 0, screenHeight: 1080) == 0)
    #expect(PanelPlacement.listHeight(count: 6, screenHeight: 1080) == 156)
    #expect(PanelPlacement.listHeight(count: 15, screenHeight: 900) == 390)
    for height: CGFloat in [720, 900, 1080, 1440, 2160] {
        let list = PanelPlacement.listHeight(count: 100, screenHeight: height)
        #expect(abs(list - height / 2) <= PanelPlacement.rowHeight / 2)
        #expect(list.truncatingRemainder(dividingBy: PanelPlacement.rowHeight) == 0)
    }
}

@Test func firstPopoverDismissalDoesNotReopen() {
    var clicks = PrimaryClickTracker()
    var shown = false
    func button(_ time: TimeInterval) {
        if clicks.claim(time) {
            shown = StatusClick.action(secondary: false, shown: shown) == .open
        }
    }
    func outside(_ time: TimeInterval) {
        if shown && clicks.claim(time) { shown = false }
    }
    button(1)
    outside(1) // Late delivery of the opening press.
    #expect(shown)
    outside(2)
    button(2) // Same press relayed to the status button after dismissal.
    #expect(!shown)
    button(2.001)
    outside(2) // Stale callback after the next press.
    #expect(shown)
    button(3)
    button(3)
    #expect(!shown)
    button(4)
    outside(5)
    #expect(!shown)
}

@Test func statusItemHitExtendsToBothMenuBarEdges() {
    let screen = CGRect(x: -1440, y: 120, width: 1440, height: 900)
    let button = CGRect(x: -440, y: 990, width: 140, height: 26)
    let bottom = screen.maxY - 39
    let target = MenuBarHit.buttonFrame(button, window: button, screenTop: screen.maxY, visibleTop: bottom)
    func hits(_ x: CGFloat, _ y: CGFloat) -> Bool {
        MenuBarHit.contains(CGPoint(x: x, y: y), in: target)
    }
    let edge = CGPoint(x: button.midX, y: screen.maxY)
    #expect(MenuBarHit.contains(edge, in: screen))
    #expect(hits(edge.x, edge.y))
    #expect(hits(button.midX, screen.maxY - 0.5))
    #expect(hits(button.midX, button.maxY))
    #expect(hits(button.midX, button.midY))
    #expect(!hits(button.minX - 0.5, screen.maxY))
    #expect(!hits(button.maxX, screen.maxY))
    #expect(hits(button.midX, button.minY - 0.5))
    #expect(hits(button.maxX - 0.5, bottom))
    #expect(!hits(button.maxX, bottom))
    #expect(!hits(button.midX, bottom - 0.5))
    #expect(!hits(button.midX, screen.maxY + 0.5))
}

@Test func autoHiddenMenuBarUsesStatusWindowHeight() {
    let button = CGRect(x: 450, y: 1300, width: 100, height: 22)
    let window = CGRect(x: 445, y: 1290, width: 110, height: 39)
    let target = MenuBarHit.buttonFrame(button, window: window, screenTop: 1329, visibleTop: 1329)
    #expect(target == CGRect(x: 450, y: 1290, width: 100, height: 39))
}
