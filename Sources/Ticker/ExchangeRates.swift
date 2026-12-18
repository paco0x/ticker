import Foundation

struct ExchangeRates: Codable, Sendable {
    let base: String
    let date: String
    let rates: [String: Double]

    // Values are local currency units per US dollar.
    func usd(_ amount: Double?, currency: String) -> Double? {
        guard let amount, amount.isFinite, amount > 0 else { return nil }
        if currency == "USD" { return amount }
        guard base == "USD", let rate = rates[currency], rate.isFinite, rate > 0 else { return nil }
        return amount / rate
    }

    static let empty = ExchangeRates(base: "USD", date: "", rates: [:])
    static let cache = URL.cachesDirectory.appending(path: "local.paco.CoinTicker.fx.json")
    static let interval: TimeInterval = 6 * 3600

    static func cached() -> ExchangeRates? {
        guard let data = try? Data(contentsOf: cache) else { return nil }
        return try? JSONDecoder().decode(Self.self, from: data)
    }

    static func latest() async throws -> ExchangeRates {
        let url = URL(string: "https://api.frankfurter.dev/v1/latest?base=USD&symbols=CNY,HKD")!
        let (data, response) = try await URLSession.shared.data(for: URLRequest(url: url, timeoutInterval: 8))
        guard (response as? HTTPURLResponse)?.statusCode == 200 else { throw Issue(tr("Exchange rate request failed", "汇率请求失败")) }
        let snapshot = try JSONDecoder().decode(Self.self, from: data)
        guard snapshot.usd(1, currency: "CNY") != nil, snapshot.usd(1, currency: "HKD") != nil
        else { throw Issue(tr("Incomplete exchange rate data", "汇率数据不完整")) }
        try? data.write(to: cache, options: .atomic)
        return snapshot
    }
}

extension Coin {
    var currencyCode: String {
        switch exchange {
        case .hk: symbol.hasPrefix("8") ? "CNY" : "HKD"
        case .sh, .sz, .bj: "CNY"
        default: "USD"
        }
    }

    func marketCapUSD(_ quote: Quote?, rates: ExchangeRates) -> Double? {
        isForex ? nil : rates.usd(quote?.capitalization, currency: currencyCode)
    }
}
