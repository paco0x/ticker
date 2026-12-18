import Foundation

enum Forex {
    // Keep the catalog local so browsing and filtering need no network or API key.
    static let catalog: [Coin] = [
        ("USD/CNY", "US Dollar / Yuan", "美元兑人民币"),
        ("USD/CNH", "US Dollar / Offshore Yuan", "美元兑离岸人民币"),
        ("USD/HKD", "US Dollar / HK Dollar", "美元兑港币"),
        ("USD/JPY", "US Dollar / Yen", "美元兑日元"),
        ("EUR/USD", "Euro / US Dollar", "欧元兑美元"),
        ("GBP/USD", "Pound / US Dollar", "英镑兑美元"),
        ("AUD/USD", "Australian Dollar / USD", "澳元兑美元"),
        ("NZD/USD", "NZ Dollar / USD", "新西兰元兑美元"),
        ("USD/SGD", "US Dollar / Singapore Dollar", "美元兑新加坡元"),
        ("USD/TWD", "US Dollar / Taiwan Dollar", "美元兑新台币"),
        ("USD/KRW", "US Dollar / Won", "美元兑韩元"),
        ("USD/CAD", "US Dollar / Canadian Dollar", "美元兑加元"),
        ("USD/CHF", "US Dollar / Swiss Franc", "美元兑瑞士法郎"),
        ("USD/THB", "US Dollar / Baht", "美元兑泰铢"),
        ("EUR/CNY", "Euro / Yuan", "欧元兑人民币"),
        ("HKD/CNY", "HK Dollar / Yuan", "港币兑人民币"),
        ("JPY/CNY", "Yen / Yuan", "日元兑人民币"),
        ("GBP/CNY", "Pound / Yuan", "英镑兑人民币"),
        ("AUD/CNY", "Australian Dollar / Yuan", "澳元兑人民币"),
        ("SGD/CNY", "Singapore Dollar / Yuan", "新加坡元兑人民币"),
        ("CAD/CNY", "Canadian Dollar / Yuan", "加元兑人民币"),
        ("EUR/JPY", "Euro / Yen", "欧元兑日元"),
        ("EUR/GBP", "Euro / Pound", "欧元兑英镑")
    ].map { Coin(id: "fx:" + $0.0, symbol: $0.0, name: $0.1, alias: $0.2) }

    static let byID = Dictionary(uniqueKeysWithValues: catalog.map { ($0.id, $0) })

    static func compact(_ text: String) -> String {
        text.uppercased().filter { !"/- ".contains($0) }
    }

    struct Snapshot: Decodable, Sendable {
        let base: String
        let timestamp: Date
        let rates: [String: Double?]

        static func decode(_ data: Data) throws -> Self {
            let decoder = JSONDecoder()
            decoder.dateDecodingStrategy = .custom { decoder in
                let raw = try decoder.singleValueContainer().decode(String.self)
                if let date = try? Date(raw, strategy: .iso8601.time(includingFractionalSeconds: true)) {
                    return date
                }
                return try Date(raw, strategy: .iso8601)
            }
            return try decoder.decode(Self.self, from: data)
        }

        var previousDay: String {
            String(timestamp.addingTimeInterval(-86400).ISO8601Format().prefix(10))
        }

        func quote(for item: Coin, previous: Double?) -> Quote? {
            guard base == "USD", item.isForex else { return nil }
            func rate(_ code: String) -> Double? { code == base ? 1 : (rates[code] ?? nil) }
            guard let from = rate(String(item.symbol.prefix(3))),
                  let to = rate(String(item.symbol.suffix(3))), from > 0, to > 0 else { return nil }
            let value = to / from
            guard value > 0, value.isFinite else { return nil }
            let change = previous.flatMap { $0 > 0 ? (value / $0 - 1) * 100 : nil }
            return Quote(value: value, change: change,
                         timestamp: timestamp.formatted(date: .abbreviated, time: .shortened))
        }
    }
}

extension Coin {
    var isForex: Bool { id.hasPrefix("fx:") }
    var isCrypto: Bool { exchange == nil && !isForex }
}

actor ForexClient {
    private var cached: Forex.Snapshot?
    private var fetched = Date.distantPast
    private var referenceDay = ""
    private var attempted = Set<String>()
    private var references: [String: Double] = [:]

    private struct Daily: Decodable {
        let base, target, date: String
        let rate: Double
    }

    private static func load(_ path: String) async throws -> Data {
        let url = URL(string: "https://fxapi.app/api/\(path).json")!
        let (data, response) = try await URLSession.shared.data(for: URLRequest(url: url, timeoutInterval: 8))
        guard (response as? HTTPURLResponse)?.statusCode == 200 else { throw URLError(.badServerResponse) }
        return data
    }

    private static func previous(_ item: Coin, day: String) async throws -> Double? {
        let path = item.symbol.lowercased()
        let data = try await load("history/\(path)/\(day)")
        let record = try JSONDecoder().decode(Daily.self, from: data)
        guard record.date == day, record.base + "/" + record.target == item.symbol,
              record.rate > 0 else { return nil }
        return record.rate
    }

    func prices(_ ids: [String]) async throws -> [String: Quote] {
        let items = ids.compactMap { Forex.byID[$0] }
        guard !items.isEmpty else { return [:] }
        if cached == nil || fetched.timeIntervalSinceNow <= -300 {
            let data = try await Self.load("usd")
            let fresh = try Forex.Snapshot.decode(data)
            try Task.checkCancellation()
            guard fresh.base == "USD", !fresh.rates.isEmpty,
                  fresh.timestamp >= (cached?.timestamp ?? .distantPast) else { throw URLError(.badServerResponse) }
            cached = fresh
            fetched = Date()
            attempted.removeAll()
        }
        guard let snapshot = cached else { return [:] }
        let day = snapshot.previousDay
        if referenceDay != day {
            referenceDay = day
            references.removeAll()
        }
        // A missing daily comparison must never hide a current rate.
        await withTaskGroup(of: (String, Double?).self) { group in
            for item in items where references[item.id] == nil && !attempted.contains(item.id) {
                group.addTask { (item.id, try? await Self.previous(item, day: day)) }
            }
            for await (id, rate) in group where !Task.isCancelled && referenceDay == day {
                attempted.insert(id)
                references[id] = rate
            }
        }
        try Task.checkCancellation()
        var result = [String: Quote]()
        for item in items {
            result[item.id] = snapshot.quote(for: item, previous: references[item.id])
        }
        return result
    }
}
