import Foundation
import Observation

struct Choices: Codable {
    private(set) var bar = ["bitcoin"]
    private(set) var menu = ["bitcoin", "ethereum"]
    static let intervals = [30, 60, 120, 300, 600, 900, 1800, 3600]
    static func intervalLabel(_ seconds: Int) -> String {
        seconds < 60 ? tr("30 sec", "30 秒") : tr("\(seconds / 60) min", "\(seconds / 60) 分钟")
    }
    var seconds = 300
    var forexIDs: [String] { menu.filter { $0.hasPrefix("fx:") } }
    var cryptoIDs: [String] { menu.filter { !$0.hasPrefix("stock:") && !$0.hasPrefix("fx:") } }
    private(set) var stocks: [String: Coin] = [:]
    private(set) var customOrder = false
    private(set) var byMarketCap = false

    init() {}

    init(from decoder: Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        stocks = try values.decodeIfPresent([String: Coin].self, forKey: .stocks) ?? [:]
        byMarketCap = try values.decodeIfPresent(Bool.self, forKey: .byMarketCap) ?? false
        customOrder = try values.decodeIfPresent(Bool.self, forKey: .customOrder) ?? false
        seconds = try values.decode(Int.self, forKey: .seconds)
        let pinned = try values.decode([String].self, forKey: .bar)
        let selected = try values.decode([String].self, forKey: .menu)
        // Older versions allowed menu-bar-only coins. Keep their pins and append them.
        var seen = Set<String>()
        bar = pinned.filter { seen.insert($0).inserted }
        seen.removeAll()
        menu = (selected + bar).filter { seen.insert($0).inserted }
    }

    func pinned(in items: [Coin]) -> [Coin] {
        let pins = Set(bar)
        return items.filter { pins.contains($0.id) }
    }

    mutating func followCatalog() {
        customOrder = false
        byMarketCap = false
    }

    mutating func sortByMarketCap() {
        customOrder = false
        byMarketCap = true
    }

    mutating func move(_ id: String, to target: String, displayed: [String]) -> Bool {
        guard id != target, let from = displayed.firstIndex(of: id),
              let to = displayed.firstIndex(of: target) else { return false }
        var ids = displayed
        ids.insert(ids.remove(at: from), at: to)
        arrange(ids)
        return true
    }

    mutating func arrange(_ ids: [String]) {
        guard ids.count == menu.count, Set(ids) == Set(menu) else { return }
        menu = ids
        customOrder = true
        byMarketCap = false
    }

    mutating func select(_ item: Coin, enabled: Bool) {
        if enabled, item.exchange != nil { stocks[item.id] = item }
        select(item.id, enabled: enabled)
    }

    mutating func select(_ id: String, enabled: Bool) {
        if enabled {
            if !menu.contains(id) { menu.append(id) }
        } else {
            stocks.removeValue(forKey: id)
            menu.removeAll { $0 == id }
            bar.removeAll { $0 == id }
        }
    }

    mutating func toggleBar(_ id: String) {
        guard menu.contains(id) else { return }
        if bar.contains(id) { bar.removeAll { $0 == id } }
        else { bar.append(id) }
    }
}

@MainActor @Observable
final class Store {
    private(set) var rotation: KeyRotation?
    private(set) var vaultError: String?
    var accounts: [Account] { rotation?.accounts ?? [] }
    private(set) var coins: [Coin] = []
    private(set) var revision = 0
    private(set) var ranking = false
    private(set) var rankings = Rankings()
    var rankError: String?
    var order = CoinOrder(rawValue: UserDefaults.standard.string(forKey: "coinOrder") ?? "") ?? .market {
        didSet {
            guard order != oldValue else { return }
            UserDefaults.standard.set(order.rawValue, forKey: "coinOrder")
            syncRanks()
        }
    }

    private(set) var rates = ExchangeRates.cached() ?? .empty
    private(set) var rateWarning: String?
    private var loadingRates = false
    private var nextRateCheck: Date = {
        let modified = try? ExchangeRates.cache.resourceValues(forKeys: [.contentModificationDateKey]).contentModificationDate
        return (modified ?? .distantPast).addingTimeInterval(ExchangeRates.interval)
    }()

    private func refreshRatesIfNeeded() {
        guard choices.stocks.values.contains(where: { $0.currencyCode != "USD" }),
              !loadingRates, Date() >= nextRateCheck else { return }
        loadingRates = true
        Task {
            defer { loadingRates = false }
            do {
                rates = try await ExchangeRates.latest()
                nextRateCheck = Date().addingTimeInterval(ExchangeRates.interval)
                rateWarning = nil
            } catch {
                nextRateCheck = Date().addingTimeInterval(300)
                rateWarning = rates.date.isEmpty ? tr("Exchange rates unavailable. Non-USD items appear last.", "汇率暂不可用，非美元标的暂排在末尾") : tr("Could not refresh exchange rates. Using rates from \(rates.date).", "汇率更新失败，沿用 \(rates.date) 的汇率")
            }
        }
    }

    var menuCoins: [Coin] {
        let list = choices.menu.map(coin)
        if choices.customOrder { return list }
        return rankings.menuOrder(list, mode: choices.byMarketCap ? .market : order, quotes: quotes, rates: rates)
    }

    func sortMenu(_ mode: CoinOrder) {
        if mode == .market {
            choices.sortByMarketCap()
            refreshRatesIfNeeded()
        } else {
            choices.arrange(rankings.ordered(menuCoins, by: mode).map(\.id))
        }
    }

    func move(_ id: String, to target: String) -> Bool {
        let displayed = menuCoins.map(\.id)
        return choices.move(id, to: target, displayed: displayed)
    }

    private var rankTask: Task<Void, Never>?
    private var index: [String: Coin] = [:]
    private(set) var quotes: [String: Quote] = [:]
    private(set) var updated: Date?
    private(set) var syncing = false
    private(set) var fetching = false
    var catalogError: String?
    var priceError: String?
    private let cache = URL.cachesDirectory.appending(path: "local.paco.CoinTicker.coins.json")
    private var catalogTask: Task<Void, Never>?
    private let forex = ForexClient()
    private var priceTask: Task<Void, Never>?
    var appearance = Appearance() {
        didSet {
            UserDefaults.standard.set(try? JSONEncoder().encode(appearance), forKey: "appearance")
        }
    }
    var choices = Choices() {
        didSet {
            UserDefaults.standard.set(try? JSONEncoder().encode(choices), forKey: "choices")
            if Set(choices.menu) != Set(oldValue.menu) || choices.seconds != oldValue.seconds {
                refresh(delay: 500)
            }
        }
    }

    init() {
        if let data = UserDefaults.standard.data(forKey: "appearance"),
           let saved = try? JSONDecoder().decode(Appearance.self, from: data) { appearance = saved }
        if let data = UserDefaults.standard.data(forKey: "choices"),
           let saved = try? JSONDecoder().decode(Choices.self, from: data) { choices = saved }
        if let data = try? Data(contentsOf: cache),
           let cached = try? JSONDecoder().decode([Coin].self, from: data) { install(cached) }
        readKeys()
        let date = try? cache.resourceValues(forKeys: [.contentModificationDateKey]).contentModificationDate
        if coins.isEmpty || (date ?? .distantPast).timeIntervalSinceNow < -86400 { sync() }
        else { syncRanks() }
        refresh()
    }

    private(set) var usNames: [String: String] = [:]
    private var lastNameLoad = Date.distantPast

    func loadNames(for stocks: [Coin]) {
        guard lastNameLoad.timeIntervalSinceNow < -86400,
              stocks.contains(where: { $0.exchange?.prefix == "us" }) else { return }
        lastNameLoad = Date()
        Task {
            async let nasdaq = USNames.load(nasdaq: true)
            async let other = USNames.load(nasdaq: false)
            usNames = await nasdaq.merging(other) { first, _ in first }
            revision += 1
        }
    }

    func coin(_ id: String) -> Coin {
        if let pair = Forex.byID[id] { return pair }
        if let stock = choices.stocks[id] {
            return stock.named(using: usNames, fallback: quotes[id]?.englishName)
        }
        return index[id] ?? Coin.defaults.first { $0.id == id } ?? Coin(id: id, symbol: id, name: id)
    }

    var title: String {
        let pinned = choices.pinned(in: menuCoins).filter { !$0.isCrypto || rotation != nil }
        guard !pinned.isEmpty else { return "" }
        return (priceError == nil ? "" : "⚠︎ ") + pinned.map {
            "\(appearance.style.label(for: $0)) \($0.display(quotes[$0.id], bar: true))"
        }.joined(separator: "   ")
    }

    private func install(_ list: [Coin]) {
        coins = list
        revision += 1
        index = Dictionary(list.map { ($0.id, $0) }, uniquingKeysWith: { first, _ in first })
    }

    func refreshExpiredOrder() {
        if rotation != nil, order != .symbol, !ranking, rankError == nil, rankings.started.timeIntervalSinceNow <= -order.lifetime {
            syncRanks()
        }
    }

    private func syncRanks() {
        rankTask?.cancel()
        ranking = false
        rankError = nil
        revision += 1
        let mode = order
        guard mode != .symbol else { rankings = Rankings(); return }
        let cached = (try? Data(contentsOf: mode.cache)).flatMap { try? JSONDecoder().decode(Rankings.self, from: $0) }
        rankings = cached ?? Rankings()
        guard let rotation else { return }
        var snapshot = rankings.started.timeIntervalSinceNow > -mode.lifetime ? rankings : Rankings()
        guard !snapshot.complete else { return }
        ranking = true
        rankTask = Task {
            defer { if !Task.isCancelled { ranking = false } }
            while !snapshot.complete {
                do {
                    if snapshot.nextPage > 1 { try await Task.sleep(for: .seconds(3)) }
                    snapshot = try await Gecko.shared.page(rotation, snapshot: snapshot, order: mode)
                    try Task.checkCancellation()
                } catch {
                    guard !Task.isCancelled else { return }
                    rankError = tr("Rankings paused. Click refresh to retry.", "排名同步暂停，点击刷新重试。")
                    return
                }
                if snapshot.nextPage == 2 || snapshot.complete || snapshot.nextPage.isMultiple(of: 10) {
                    rankings = snapshot
                    revision += 1
                }
            }
        }
    }

    private func readKeys() {
        do {
            rotation = KeyRotation(try Vault.read())
            vaultError = nil
        } catch { vaultError = error.localizedDescription }
    }

    func retryVault() {
        readKeys()
        if vaultError == nil { sync(); refresh() }
    }

    func saveKeys(_ updatedKeys: [Account]) throws {
        guard vaultError == nil else { throw Issue(tr("Retry Keychain access first.", "请先重新读取钥匙串")) }
        guard Set(updatedKeys.map(\.key)).count == updatedKeys.count else {
            throw Issue(tr("This API key is already saved.", "这个 API Key 已经添加过了"))
        }
        try Vault.store(updatedKeys)
        rotation = KeyRotation(updatedKeys)
        quotes = quotes.filter { $0.key.hasPrefix("stock:") || $0.key.hasPrefix("fx:") }
        updated = nil
        rankError = nil
        sync()
        refresh()
    }

    func sync() {
        rankTask?.cancel()
        ranking = false
        catalogTask?.cancel()
        syncing = false
        catalogError = nil
        guard let rotation else { return }
        syncing = true
        catalogTask = Task {
            do {
                let list = try await Gecko.shared.catalog(rotation, cache: cache)
                guard !Task.isCancelled else { return }
                install(list)
            } catch {
                guard !Task.isCancelled else { return }
                catalogError = error.localizedDescription
            }
            syncing = false
            syncRanks()
        }
    }

    func refresh(delay: Int = 0) {
        priceTask?.cancel()
        fetching = false
        priceError = nil
        let stocks = choices.menu.filter { $0.hasPrefix("stock:") }
        let crypto = choices.cryptoIDs
        let pairs = choices.forexIDs
        let rotation = self.rotation
        guard !stocks.isEmpty || !pairs.isEmpty || (rotation != nil && !crypto.isEmpty) else { updated = nil; quotes = [:]; return }
        priceTask = Task {
            if delay > 0 { try? await Task.sleep(for: .milliseconds(delay)) }
            while !Task.isCancelled {
                refreshExpiredOrder()
                refreshRatesIfNeeded()
                loadNames(for: Array(choices.stocks.values))
                fetching = true
                var errors = [String]()
                var next = [String: Quote]()
                async let stockResult = Stocks.prices(stocks)
                async let fxResult = forex.prices(pairs)
                if let rotation, !crypto.isEmpty {
                    do { next = try await Gecko.shared.prices(rotation, ids: crypto) }
                    catch {
                        errors.append(tr("Showing previous CoinGecko prices · ", "CoinGecko 更新失败，保留旧报价 · ") + error.localizedDescription)
                        for id in crypto { next[id] = quotes[id] }
                    }
                }
                do {
                    let batch = try await stockResult
                    next.merge(batch) { _, new in new }
                    if batch.count != stocks.count { errors.append(tr("Some stock quotes are unavailable.", "部分股票暂无报价")) }
                } catch {
                    errors.append(tr("Showing previous stock prices · ", "股票更新失败，保留旧报价 · ") + error.localizedDescription)
                    for id in stocks { next[id] = quotes[id] }
                }
                guard !Task.isCancelled else { return }
                let batch = (try? await fxResult) ?? [:]
                guard !Task.isCancelled else { return }
                next.merge(batch) { _, new in new }
                if batch.count != pairs.count {
                    errors.append(tr("Some FX rates are unavailable. Previous rates kept where possible.", "部分汇率暂不可用，已尽量保留旧报价。"))
                    for id in pairs where batch[id] == nil { next[id] = quotes[id] }
                }
                quotes = next
                if errors.isEmpty { updated = next.isEmpty ? nil : Date() }
                priceError = errors.isEmpty ? nil : errors.joined(separator: " · ")
                fetching = false
                try? await Task.sleep(for: .seconds(choices.seconds))
            }
        }
    }
}
