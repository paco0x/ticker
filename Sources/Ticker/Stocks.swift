import Foundation
import CoreFoundation

enum Exchange: String, Codable, Sendable {
    case nasdaq, nyse, us, hk, sh, sz, bj

    var label: String {
        switch self {
        case .nasdaq: tr("Nasdaq", "纳斯达克")
        case .nyse: tr("NYSE", "纽交所")
        case .us: tr("US stocks", "美股")
        case .hk: tr("Hong Kong", "港股")
        case .sh: tr("Shanghai", "A 股 · 沪")
        case .sz: tr("Shenzhen", "A 股 · 深")
        case .bj: tr("Beijing", "A 股 · 北")
        }
    }

    var prefix: String {
        switch self {
        case .nasdaq, .nyse, .us: "us"
        default: rawValue
        }
    }

    func stock(_ symbol: String, name: String) -> Coin {
        Coin(id: "stock:" + prefix + symbol, symbol: symbol, name: name, exchange: self)
    }
}

extension Coin {
    // Presentation aliases only. IDs, quote requests and currency use the HK code.
    static let hkLabels = [
        "02015": "LI", "09866": "NIO", "09868": "XPEV", "09988": "BABA",
        "09618": "JD", "09888": "BIDU", "09999": "NTES", "09626": "BILI",
        "09961": "TCOM", "01024": "快手", "01810": "小米", "00700": "腾讯",
        "03690": "美团", "01211": "BYD"
    ]

    private static let hkEnglishNames = [
        "02015": "Li Auto", "09866": "NIO", "09868": "XPeng", "09988": "Alibaba",
        "09618": "JD.com", "09888": "Baidu", "09999": "NetEase", "09626": "Bilibili",
        "09961": "Trip.com", "01024": "Kuaishou", "01810": "Xiaomi", "00700": "Tencent",
        "03690": "Meituan", "01211": "BYD", "00005": "HSBC"
    ]

    var displayName: String {
        if isForex { return tr(name, alias ?? name) }
        guard exchange != nil else { return name }
        return displayName(in: LanguageSettings.shared.resolved)
    }

    func displayName(in language: AppLanguage) -> String {
        guard language == .english, let exchange, exchange.prefix != "us" else { return name }
        if exchange == .hk, let english = Self.hkEnglishNames[symbol] { return english }
        guard name.contains(where: { !$0.isASCII }) else { return name }
        return name.applyingTransform(.toLatin, reverse: false)?
            .applyingTransform(.stripDiacritics, reverse: false)?.capitalized ?? symbol
    }

    var displaySymbol: String {
        guard exchange == .hk else { return symbol.uppercased() }
        return hkSymbol(in: LanguageSettings.shared.resolved)
    }

    func hkSymbol(in language: AppLanguage) -> String {
        if let label = Self.hkLabels[symbol] {
            if language == .english && !label.allSatisfy({ $0.isASCII }) {
                return displayName(in: language)
            }
            return label
        }
        let short = displayName(in: language).trimmingCharacters(in: .whitespaces)
        return short.isEmpty ? symbol : String(short.prefix(4))
    }

    var rowName: String {
        let title = displayName
        guard exchange == .hk else { return title }
        return title == displaySymbol ? symbol : title + " · " + symbol
    }

    var source: String { isForex ? tr("Forex", "外汇") : exchange?.label ?? "CoinGecko" }

    var detail: String {
        if isForex { return "fxapi.app" }
        guard let exchange else { return id }
        return (exchange == .hk ? symbol + " · " : "") + tr("Tencent Finance · ", "腾讯行情 · ") + currency
    }
    var currency: String {
        switch currencyCode {
        case "HKD": "HK$"
        case "CNY": "¥"
        default: "$"
        }
    }

    func display(_ quote: Quote?, bar: Bool = false) -> String {
        guard let value = quote?.value else { return "—" }
        if isForex {
            let digits = value < 0.1 ? 6 : 4
            return value.formatted(.number.locale(Locale(identifier: "en_US")).precision(.fractionLength(digits)))
        }
        if exchange == nil { return (bar ? "" : "$") + compactPrice(value) }
        let amount = value.formatted(.number.locale(Locale(identifier: "en_US")).precision(.fractionLength(2...4)))
        return currency + amount
    }
}

enum Stocks {
    static func hints(_ text: String) throws -> [Coin] {
        guard let start = text.firstIndex(of: "\""), let end = text.lastIndex(of: "\""), start < end else {
            throw Issue(tr("Invalid stock search response", "股票搜索响应异常"))
        }
        let decoded = try JSONDecoder().decode(String.self, from: Data(text[start...end].utf8))
        var seen = Set<String>()
        var matches = [Coin]()
        for entry in decoded.split(separator: "^") {
            let parts = entry.components(separatedBy: "~")
            guard parts.count >= 5, parts[4] == "GP" || parts[4] == "GP-A" else { continue }
            var symbol = parts[1].uppercased()
            let market: Exchange
            if parts[0] == "us" {
                if let dot = symbol.lastIndex(of: ".") {
                    let suffix = String(symbol[dot...])
                    market = suffix == ".OQ" ? .nasdaq : suffix == ".N" ? .nyse : .us
                    symbol = String(symbol[..<dot])
                } else { market = .us }
            } else if let exchange = Exchange(rawValue: parts[0]) {
                market = exchange
            } else { continue }
            guard symbol.range(of: "^[A-Z0-9][A-Z0-9.-]{0,14}$", options: .regularExpression) != nil else { continue }
            let stock = market.stock(symbol, name: parts[2])
            if seen.insert(stock.id).inserted { matches.append(stock) }
        }
        return matches
    }

    static func fetch(_ url: URL) async throws -> String {
        let (data, response) = try await URLSession.shared.data(for: URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 10))
        let gb = String.Encoding(rawValue: CFStringConvertEncodingToNSStringEncoding(CFStringEncoding(CFStringEncodings.GB_18030_2000.rawValue)))
        guard (response as? HTTPURLResponse)?.statusCode == 200,
              let text = String(data: data, encoding: .utf8) ?? String(data: data, encoding: gb) else {
            throw Issue(tr("Invalid stock quote response", "股票行情响应异常"))
        }
        return text
    }

    static func search(_ input: String) async throws -> [Coin] {
        let term = input.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !term.isEmpty, term.count <= 40 else { return [] }
        var url = URLComponents(string: "https://smartbox.gtimg.cn/s3/")!
        url.queryItems = [URLQueryItem(name: "v", value: "2"), URLQueryItem(name: "q", value: term),
                          URLQueryItem(name: "t", value: "all")]
        var matches = try hints(await fetch(url.url!))
        if let code = Coin.hkLabels.first(where: { $0.value.uppercased() == term.uppercased() })?.key,
           !matches.contains(where: { $0.exchange == .hk && $0.symbol == code }) {
            var lookup = url
            lookup.queryItems = [URLQueryItem(name: "v", value: "2"), URLQueryItem(name: "q", value: code),
                                 URLQueryItem(name: "t", value: "all")]
            if let extra = try? hints(await fetch(lookup.url!)),
               let hk = extra.first(where: { $0.exchange == .hk && $0.symbol == code }) {
                matches.insert(hk, at: 0)
            }
        }
        if term.range(of: "^92[0-9]{4}$", options: .regularExpression) != nil,
           !matches.contains(where: { $0.exchange == .bj && $0.symbol == term }) {
            let code = "bj" + term
            let result = try await fetch(URL(string: "https://qt.gtimg.cn/q=" + code)!)
            if let fields = records(result)[code], fields[2] == term {
                matches.insert(Exchange.bj.stock(term, name: fields[1]), at: 0)
            }
        }
        return matches
    }

    static func records(_ text: String) -> [String: [String]] {
        var result = [String: [String]]()
        for line in text.components(separatedBy: ";") {
            let parts = line.trimmingCharacters(in: .whitespacesAndNewlines).components(separatedBy: "\"")
            guard parts.count >= 3, parts[0].hasPrefix("v_"), parts[0].hasSuffix("=") else { continue }
            let fields = parts[1].components(separatedBy: "~")
            if fields.count > 32 { result[String(parts[0].dropFirst(2).dropLast())] = fields }
        }
        return result
    }

    static func parse(_ text: String) -> [String: Quote] {
        var result = [String: Quote]()
        for (code, fields) in records(text) {
            guard let value = Double(fields[3]), value.isFinite, value > 0 else { continue }
            let time = fields[30]
            result["stock:" + code] = Quote(value: value, change: Double(fields[32]),
                timestamp: time.count == 14 && time.allSatisfy(\.isNumber)
                    ? "\(time.prefix(8)) \(time.dropFirst(8).prefix(2)):\(time.dropFirst(10).prefix(2))" : time,
                // Tencent field 45 is total capitalization in 100 million local units.
                capitalization: fields.count > 45 ? Double(fields[45]).map { $0 * 100_000_000 } : nil,
                englishName: code.hasPrefix("us") && fields.count > 46 && !fields[46].isEmpty ? fields[46] : nil)
        }
        return result
    }

    static func prices(_ ids: [String]) async throws -> [String: Quote] {
        var result = [String: Quote]()
        for offset in stride(from: 0, to: ids.count, by: 40) {
            try Task.checkCancellation()
            let codes = ids.dropFirst(offset).prefix(40).map { String($0.dropFirst(6)) }
            guard codes.allSatisfy({ $0.range(of: "^(us|hk|sh|sz|bj)[A-Z0-9.-]{1,15}$", options: .regularExpression) != nil }),
                  let url = URL(string: "https://qt.gtimg.cn/q=" + codes.joined(separator: ",")) else {
                throw Issue(tr("Invalid stock symbol", "股票代码格式错误"))
            }
            result.merge(try parse(await fetch(url))) { _, new in new }
        }
        return result
    }
}
