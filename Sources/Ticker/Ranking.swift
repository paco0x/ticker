import Foundation

enum CoinOrder: String, CaseIterable, Sendable {
    case market, volume, symbol

    var label: String {
        switch self {
        case .market: tr("Market cap ↓", "市值 ↓")
        case .volume: tr("24h volume ↓", "24 小时交易量 ↓")
        case .symbol: tr("Symbol A–Z", "首字母 A–Z")
        }
    }

    var cache: URL {
        let name = self == .volume ? "volume" : "ranks"
        return URL.cachesDirectory.appending(path: "local.paco.CoinTicker.\(name).json")
    }

    var lifetime: TimeInterval { self == .volume ? 86400 : 7 * 86400 }
}

struct MarketRow: Decodable, Sendable {
    let id: String
    let market_cap_rank: Int?
    let total_volume: Double?
}

struct Rankings: Codable, Sendable {
    var values: [String: Int] = [:]
    var nextPage = 1
    var started = Date()
    var complete = false

    mutating func append(_ rows: [MarketRow], order: CoinOrder = .market) {
        var hasData = false
        for (offset, row) in rows.enumerated() {
            // CoinGecko returns volume in descending order, without an explicit rank.
            let rank = order == .volume
                ? row.total_volume.map { _ in (nextPage - 1) * 250 + offset + 1 }
                : row.market_cap_rank
            if let rank {
                hasData = true
                values[row.id] = rank
            }
        }
        nextPage += 1
        complete = rows.count < 250 || !hasData
    }

    func ordered(_ coins: [Coin], by order: CoinOrder = .market) -> [Coin] {
        // FX has no market cap or volume. Keep pairs together in watchlist order.
        let pairs = coins.filter(\.isForex)
        let assets = pairs.isEmpty ? coins : coins.filter { !$0.isForex }
        return orderedAssets(assets, by: order) + pairs
    }

    private func orderedAssets(_ coins: [Coin], by order: CoinOrder) -> [Coin] {
        if order == .symbol {
            var keyed: [(symbol: String, coin: Coin)] = coins.map { ($0.displaySymbol, $0) }
            keyed.sort { left, right in
                if left.symbol == right.symbol { return left.coin.id < right.coin.id }
                return left.symbol < right.symbol
            }
            return keyed.map { $0.coin }
        }
        var ranked: [(coin: Coin, rank: Int)] = []
        var rest: [Coin] = []
        for coin in coins {
            if let rank = values[coin.id] { ranked.append((coin, rank)) }
            else { rest.append(coin) }
        }
        return ranked.sorted { $0.rank < $1.rank }.map(\.coin) + rest
    }
}

extension Gecko {
    func markets(_ account: Account, page: Int, order: CoinOrder = .market) -> URLRequest {
        var req = request(account)
        var url = URLComponents(url: req.url!, resolvingAgainstBaseURL: false)!
        url.path = "/api/v3/coins/markets"
        url.queryItems = [
            URLQueryItem(name: "vs_currency", value: "usd"),
            URLQueryItem(name: "order", value: order == .volume ? "volume_desc" : "market_cap_desc"),
            URLQueryItem(name: "per_page", value: "250"),
            URLQueryItem(name: "page", value: String(page))
        ]
        req.url = url.url
        return req
    }

    func page(_ keys: KeyRotation, snapshot: Rankings, order: CoinOrder) async throws -> Rankings {
        let rows: [MarketRow] = try await load(markets(keys.next(), page: snapshot.nextPage, order: order))
        try Task.checkCancellation()
        var next = snapshot
        next.append(rows, order: order)
        try? JSONEncoder().encode(next).write(to: order.cache, options: .atomic)
        return next
    }
}

extension Rankings {
    func menuOrder(_ items: [Coin], mode: CoinOrder, quotes: [String: Quote],
                   rates: ExchangeRates = .empty) -> [Coin] {
        guard mode == .market else { return ordered(items, by: mode) }
        var known: [(item: Coin, cap: Double)] = []
        var missing: [Coin] = []
        for item in items {
            if let cap = item.marketCapUSD(quotes[item.id], rates: rates) {
                known.append((item, cap))
            } else {
                missing.append(item)
            }
        }
        return known.sorted { $0.cap > $1.cap }.map(\.item) + ordered(missing)
    }
}
