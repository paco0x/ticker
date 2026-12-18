import Foundation
import Testing
@testable import Ticker

@Test func forexCatalogAndSearch() throws {
    let pair = try #require(Forex.byID["fx:USD/CNY"])
    #expect(Forex.catalog.count == Forex.byID.count)
    for text in ["USD/CNY", "usdcny", "USD-CNY", "美元兑人民币", "yuan", "人民币"] {
        #expect(Coin.search(text, in: Forex.catalog).first?.id == pair.id)
    }
    #expect(SearchSource.forex.includes(pair))
    #expect(!SearchSource.crypto.includes(pair))
    #expect(!SearchSource.forex.includes(Coin.defaults[0]))
    #expect(SearchSource.all.stockQuery("usdcny", selectedOnly: false).isEmpty)
    #expect(SearchSource.forex.stockQuery("USD", selectedOnly: false).isEmpty)
    #expect(SymbolStyle.short.label(for: pair) == "USD/CNY")
}

@Test func forexSelectionSurvivesRestart() throws {
    let pair = try #require(Forex.byID["fx:USD/CNY"])
    var choices = Choices()
    choices.select(pair, enabled: true)
    choices.toggleBar(pair.id)
    var restored = try JSONDecoder().decode(Choices.self, from: JSONEncoder().encode(choices))
    #expect(restored.forexIDs == [pair.id])
    #expect(restored.cryptoIDs == ["bitcoin", "ethereum"])
    #expect(restored.stocks.isEmpty)
    #expect(restored.bar.contains(pair.id))
    restored.select(pair, enabled: false)
    #expect(restored.forexIDs.isEmpty)
    #expect(!restored.bar.contains(pair.id))
}

@Test func forexSnapshotAndComparison() throws {
    let data = Data(#"{"base":"USD","timestamp":"2026-01-01T00:02:10.266Z","rates":{"CNY":7,"EUR":0.8,"JPY":150,"HKD":0,"VEB":null,"CNH":null}}"#.utf8)
    let fx = try Forex.Snapshot.decode(data)
    #expect(fx.previousDay == "2025-12-31")
    let pair = try #require(Forex.byID["fx:USD/CNY"])
    let quote = try #require(fx.quote(for: pair, previous: 8))
    #expect(quote.change == -12.5)
    #expect(quote.timestamp != nil)
    #expect(pair.display(quote) == "7.0000")
    #expect(pair.marketCapUSD(quote, rates: .empty) == nil)
    let euro = try #require(Forex.byID["fx:EUR/USD"])
    #expect(fx.quote(for: euro, previous: nil)?.value == 1.25)
    let cross = try #require(Forex.byID["fx:EUR/CNY"])
    #expect(fx.quote(for: cross, previous: nil)?.value == 8.75)
    #expect(fx.quote(for: cross, previous: 0)?.change == nil)
    let yen = try #require(Forex.byID["fx:JPY/CNY"])
    #expect(yen.display(fx.quote(for: yen, previous: nil)) == "0.046667")
    for id in ["fx:USD/CNH", "fx:HKD/CNY"] {
        let missing = try #require(Forex.byID[id])
        #expect(fx.quote(for: missing, previous: 7) == nil)
    }
}

@Test(.enabled(if: ProcessInfo.processInfo.environment["TICKER_TEST_FX_LIVE"] == "1"))
func forexLiveQuotes() async throws {
    let client = ForexClient()
    let ids = ["fx:USD/CNY", "fx:USD/CNH", "fx:EUR/USD"]
    let quotes = try await client.prices(ids)
    for id in ids {
        let q = try #require(quotes[id])
        #expect((q.value ?? 0) > 0)
        #expect(q.change != nil)
        #expect(q.timestamp != nil)
    }
}


@Test func forexComesLastInMixedWatchlist() throws {
    let usd = try #require(Forex.byID["fx:USD/CNY"])
    let eur = try #require(Forex.byID["fx:EUR/USD"])
    let stocks = [Exchange.nasdaq.stock("NVDA", name: "NVIDIA"),
                  Exchange.hk.stock("02015", name: "Li Auto"),
                  Exchange.sh.stock("600519", name: "Moutai")]
    let list = [usd, stocks[0], Coin.defaults[0], eur, stocks[1], stocks[2]]
    let quotes = [usd.id: Quote(value: 7, change: nil, capitalization: 1e15)]
    for mode in CoinOrder.allCases {
        let sorted = Rankings().menuOrder(list, mode: mode, quotes: quotes)
        #expect(sorted.suffix(2).map(\.id) == [usd.id, eur.id])
        #expect(Set(sorted.map(\.id)) == Set(list.map(\.id)))
    }
}
