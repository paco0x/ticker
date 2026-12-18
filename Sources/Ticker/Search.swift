import Foundation

extension Coin {
    static func search(_ query: String, in coins: [Coin]) -> [Coin] {
        let term = query.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !term.isEmpty else { return coins }

        var exact = [Coin]()
        var prefixes = [Coin]()
        var partial = [Coin]()
        var details = [Coin]()
        for coin in coins {
            let ticker = coin.symbol.lowercased()
            let label = coin.isForex ? Forex.compact(ticker).lowercased()
                : coin.exchange == .hk ? coin.displaySymbol.lowercased() : ticker
            if coin.isForex && label == Forex.compact(term).lowercased() {
                exact.append(coin)
                continue
            }
            if ticker == term || label == term {
                exact.append(coin)
            } else if ticker.hasPrefix(term) || label.hasPrefix(term) {
                prefixes.append(coin)
            } else if ticker.contains(term) || label.contains(term) {
                partial.append(coin)
            } else if coin.name.lowercased().contains(term) || coin.alias?.lowercased().contains(term) == true ||
                        coin.id.lowercased().contains(term) || (coin.exchange != nil && coin.displayName.lowercased().contains(term)) {
                details.append(coin)
            }
        }
        return exact + prefixes + partial + details
    }
}

actor CatalogSearch {
    private var lastRevision: Int?
    private var sorted: [Coin] = []

    func filter(_ term: String, coins: [Coin], order: CoinOrder, rankings: Rankings,
                catalogRevision: Int?) throws -> [Coin] {
        try Task.checkCancellation()
        guard let catalogRevision else {
            return try results(term, coins: rankings.ordered(coins, by: order))
        }
        if lastRevision != catalogRevision {
            sorted = rankings.ordered(coins, by: order)
            lastRevision = catalogRevision
        }
        return try results(term, coins: sorted)
    }

    func results(_ term: String, coins: [Coin]) throws -> [Coin] {
        try Task.checkCancellation()
        return Coin.search(term, in: coins)
    }
}

extension Coin {
    static func combined(local: [Coin], remote: [Coin], query: String) -> [Coin] {
        guard !remote.isEmpty else { return local }
        let term = query.uppercased()
        let exact = local.prefix { $0.symbol.uppercased() == term }
        let stocks = remote.sorted { lhs, rhs in
            (lhs.symbol == term || lhs.displaySymbol == term) && rhs.symbol != term && rhs.displaySymbol != term
        }
        return Array(exact) + stocks + local.dropFirst(exact.count)
    }
}

enum SearchSource: CaseIterable, Sendable {
    case all, crypto, forex, us, hk, mainland

    var title: String {
        switch self {
        case .all: tr("All", "全部")
        case .forex: tr("Forex", "外汇")
        case .crypto: tr("Crypto", "加密货币")
        case .us: tr("US stocks", "美股")
        case .hk: tr("Hong Kong", "港股")
        case .mainland: tr("A-shares", "A 股")
        }
    }

    func includes(_ item: Coin) -> Bool {
        if item.isForex { return self == .all || self == .forex }
        return switch item.exchange {
        case nil: self == .all || self == .crypto
        case .nasdaq, .nyse, .us: self == .all || self == .us
        case .hk: self == .all || self == .hk
        case .sh, .sz, .bj: self == .all || self == .mainland
        }
    }

    func stockQuery(_ query: String, selectedOnly: Bool) -> String {
        guard !selectedOnly, self != .crypto, self != .forex else { return "" }
        let compact = Forex.compact(query)
        if self == .all && Forex.catalog.contains(where: { Forex.compact($0.symbol) == compact || $0.alias == query }) {
            return ""
        }
        return query.trimmingCharacters(in: .whitespacesAndNewlines)
    }
}
