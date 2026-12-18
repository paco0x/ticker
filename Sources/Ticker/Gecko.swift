import Foundation
import Security

struct Coin: Codable, Identifiable, Sendable {
    let id, symbol, name: String
    var exchange: Exchange? = nil
    var alias: String? = nil
    static let defaults = [
        Coin(id: "bitcoin", symbol: "btc", name: "Bitcoin"),
        Coin(id: "ethereum", symbol: "eth", name: "Ethereum")
    ]
}

struct Quote: Decodable, Sendable {
    let value: Double?
    let change: Double?
    var timestamp: String? = nil
    var capitalization: Double? = nil
    var englishName: String? = nil

    enum CodingKeys: String, CodingKey {
        case value = "usd", change = "usd_24h_change", capitalization = "usd_market_cap"
    }
}

func price(_ value: Double?) -> String {
    guard let value else { return "—" }
    if value > 0 && value < 1e-10 { return "<$0.0000000001" }
    let digits = value >= 1 || value == 0 ? 2 : min(10, Int(-floor(log10(value))) + 3)
    return "$" + value.formatted(.number.locale(Locale(identifier: "en_US")).precision(.fractionLength(2...digits)))
}

enum Plan: String, Codable, CaseIterable {
    case demo = "Demo", pro = "Pro"
}

struct Account: Codable, Sendable, Equatable {
    let plan: Plan
    let key: String

    var masked: String { "••••••••" + (key.count > 8 ? String(key.suffix(4)) : "") }
}

// One cursor shared across catalog, market pages and price batches.
actor KeyRotation {
    nonisolated let accounts: [Account]
    private var cursor = 0

    init?(_ accounts: [Account]) {
        guard !accounts.isEmpty else { return nil }
        self.accounts = accounts
    }

    func next() throws -> Account {
        try Task.checkCancellation()
        defer { cursor = (cursor + 1) % accounts.count }
        return accounts[cursor]
    }
}

struct Issue: LocalizedError {
    let errorDescription: String?
    init(_ message: String) { errorDescription = message }
}

enum Vault {
    static var query: [String: Any] {
        [kSecClass as String: kSecClassGenericPassword,
         kSecAttrService as String: "local.paco.CoinTicker",
         kSecAttrAccount as String: "CoinGecko"]
    }

    static func check(_ status: OSStatus) throws {
        if status != errSecSuccess { throw Issue(tr("Cannot access Keychain (\(status))", "无法访问钥匙串（\(status)）")) }
    }

    static func decode(_ data: Data) throws -> [Account] {
        let decoder = JSONDecoder()
        if let legacy = try? decoder.decode(Account.self, from: data) { return [legacy] }
        return try decoder.decode([Account].self, from: data)
    }

    static func read() throws -> [Account] {
        var request = query
        request[kSecReturnData as String] = true
        var result: CFTypeRef?
        let status = SecItemCopyMatching(request as CFDictionary, &result)
        if status == errSecItemNotFound { return [] }
        try check(status)
        guard let data = result as? Data else { throw Issue(tr("Cannot read the API key", "无法读取密钥")) }
        return try decode(data)
    }

    static func store(_ accounts: [Account]) throws {
        if accounts.isEmpty {
            let status = SecItemDelete(query as CFDictionary)
            if status != errSecItemNotFound { try check(status) }
            return
        }
        let fields = [kSecValueData as String: try JSONEncoder().encode(accounts)]
        let status = SecItemUpdate(query as CFDictionary, fields as CFDictionary)
        if status == errSecItemNotFound {
            try check(SecItemAdd(query.merging(fields) { _, new in new } as CFDictionary, nil))
        } else { try check(status) }
    }
}

final class Gecko: NSObject, URLSessionTaskDelegate {
    static let shared = Gecko()
    private let session = URLSession(configuration: .ephemeral)

    func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest, completionHandler: @escaping @Sendable (URLRequest?) -> Void) {
        completionHandler(nil)
    }

    func request(_ account: Account, ids: [String]? = nil) -> URLRequest {
        let host = account.plan == .demo ? "api" : "pro-api"
        var url = URLComponents(string: "https://\(host).coingecko.com/api/v3/")!
        if let ids {
            url.path += "simple/price"
            url.queryItems = [URLQueryItem(name: "ids", value: ids.joined(separator: ",")),
                              URLQueryItem(name: "vs_currencies", value: "usd"),
                              URLQueryItem(name: "include_market_cap", value: "true"),
                              URLQueryItem(name: "include_24hr_change", value: "true")]
        } else { url.path += "coins/list" }
        var request = URLRequest(url: url.url!, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 30)
        request.setValue(account.key, forHTTPHeaderField: "x-cg-\(account.plan.rawValue.lowercased())-api-key")
        return request
    }

    func load<T: Decodable>(_ request: URLRequest) async throws -> T {
        let (data, response) = try await session.data(for: request, delegate: self)
        switch (response as? HTTPURLResponse)?.statusCode ?? 0 {
        case 200: return try JSONDecoder().decode(T.self, from: data)
        case 401, 403: throw Issue(tr("Check your API key and plan.", "请检查 API Key 和套餐类型"))
        case 429: throw Issue(tr("Rate limit reached. Increase the refresh interval.", "请求过于频繁，请延长刷新间隔"))
        case let code: throw Issue(tr("CoinGecko request failed (\(code))", "CoinGecko 请求失败（\(code)）"))
        }
    }

    func catalog(_ keys: KeyRotation, cache: URL) async throws -> [Coin] {
        let coins: [Coin] = try await load(request(keys.next()))
        guard !coins.isEmpty else { throw Issue(tr("The coin list is empty.", "代币列表为空")) }
        try Task.checkCancellation()
        try? JSONEncoder().encode(coins).write(to: cache, options: .atomic)
        return coins
    }

    func prices(_ keys: KeyRotation, ids: [String]) async throws -> [String: Quote] {
        var results = [String: Quote]()
        for start in stride(from: 0, to: ids.count, by: 50) {
            try Task.checkCancellation()
            let batch = Array(ids.dropFirst(start).prefix(50))
            let quotes: [String: Quote] = try await load(request(keys.next(), ids: batch))
            results.merge(quotes) { _, new in new }
        }
        return results
    }
}
