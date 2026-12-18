import Foundation

enum USNames {
    static func parse(_ text: String, nasdaq: Bool) -> [String: String] {
        var result = [String: String]()
        let testColumn = nasdaq ? 3 : 6
        for line in text.split(whereSeparator: \.isNewline).dropFirst() {
            let fields = line.split(separator: "|", omittingEmptySubsequences: false)
            guard fields.count > testColumn, fields[testColumn] == "N", !fields[0].isEmpty else { continue }
            var name = String(fields[1]).trimmingCharacters(in: .whitespaces)
            for suffix in [" - Common Stock", " - Ordinary Shares", " Common Stock"] where name.hasSuffix(suffix) {
                name.removeLast(suffix.count)
                break
            }
            if !name.isEmpty { result[String(fields[0])] = name }
        }
        return result
    }

    static func load(nasdaq: Bool) async -> [String: String] {
        let file = nasdaq ? "nasdaqlisted" : "otherlisted"
        let cache = URL.cachesDirectory.appending(path: "local.paco.CoinTicker.\(file).json")
        let cached = (try? Data(contentsOf: cache)).flatMap {
            try? JSONDecoder().decode([String: String].self, from: $0)
        }
        if let cached, let modified = try? cache.resourceValues(forKeys: [.contentModificationDateKey]).contentModificationDate,
           modified.timeIntervalSinceNow > -86400 { return cached }
        let url = URL(string: "https://www.nasdaqtrader.com/dynamic/SymDir/\(file).txt")!
        guard let text = try? await Stocks.fetch(url) else { return cached ?? [:] }
        let names = parse(text, nasdaq: nasdaq)
        guard !names.isEmpty else { return cached ?? [:] }
        try? JSONEncoder().encode(names).write(to: cache, options: .atomic)
        return names
    }
}

extension Coin {
    func named(using names: [String: String], fallback: String? = nil) -> Coin {
        guard exchange?.prefix == "us" else { return self }
        let original = name.contains(where: { $0.isLetter && $0.isASCII }) && name.allSatisfy(\.isASCII) ? name : symbol
        let display = names[symbol] ?? fallback ?? original
        return Coin(id: id, symbol: symbol, name: display, exchange: exchange, alias: alias ?? name)
    }
}
