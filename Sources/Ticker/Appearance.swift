import Foundation

enum SymbolStyle: String, Codable, CaseIterable {
    case short, initial, ticker

    var title: String {
        switch self {
        case .short: tr("Short  ₿  Ξ  S", "简写  ₿  Ξ  S")
        case .initial: tr("Initial  B  E  S", "首字母  B  E  S")
        case .ticker: tr("Full  BTC  ETH", "完整  BTC  ETH")
        }
    }

    func label(for coin: Coin) -> String {
        let ticker = coin.displaySymbol
        if coin.exchange != nil { return ticker }
        switch self {
        case .short:
            switch coin.id {
            case "bitcoin": return "₿"
            case "ethereum": return "Ξ"
            default: return String(ticker.prefix(1))
            }
        case .initial: return String(ticker.prefix(1))
        case .ticker: return ticker
        }
    }
}

struct Appearance: Codable {
    var style = SymbolStyle.short
    var size = 11
    var bold = false
}

func compactPrice(_ value: Double?) -> String {
    guard let value, value.isFinite, value >= 0 else { return "—" }
    if value > 0 && value < 1e-8 {
        return String(format: "%.2g", value)
    }
    let digits = value >= 100 || value == 0 ? 0 : max(0, 2 - Int(floor(log10(value))))
    return value.formatted(.number.locale(Locale(identifier: "en_US")).precision(.fractionLength(digits)))
}
