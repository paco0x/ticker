import SwiftUI

struct Preferences: View {
    @Bindable var store: Store
    @State private var managingKeys = false
    @State private var search = ""
    @State private var selectedOnly = false


    @State private var local: [Coin] = []
    @State private var remote: [Coin] = []
    @State private var stockError: String?
    @State private var searching = false
    @State private var source = SearchSource.all

    private var stockQuery: String {
        source.stockQuery(search, selectedOnly: selectedOnly)
    }

    private var results: [Coin] {
        if selectedOnly { return local.filter(source.includes) }
        if source == .forex { return Coin.search(search, in: Forex.catalog) }
        if source == .crypto { return local }
        let stocks = remote.map { $0.named(using: store.usNames, fallback: store.quotes[$0.id]?.englishName) }
        if source == .all {
            let pairs = Coin.search(search, in: Forex.catalog)
            if !search.isEmpty && stockQuery.isEmpty { return pairs + local }
            let combined = Coin.combined(local: local, remote: stocks, query: stockQuery)
            if search.isEmpty { return combined + pairs }
            let exact = combined.prefix { $0.symbol.uppercased() == search.uppercased() }
            return Array(exact) + pairs + combined.dropFirst(exact.count)
        }
        if stockQuery.isEmpty { return store.menuCoins.filter(source.includes) }
        return stocks.filter(source.includes)
    }

    private var emptyMessage: String {
        if !search.isEmpty { return tr("No matches", "未找到匹配项") }
        if selectedOnly { return tr("No watchlist items from this source", "该来源暂无自选") }
        switch source {
        case .us: return tr("Enter a US stock name or symbol, such as AAPL", "输入美股名称或代码，例如 AAPL")
        case .hk: return tr("Enter a Hong Kong stock name or code, such as 00700", "输入港股名称或代码，例如 00700")
        case .mainland: return tr("Enter an A-share name or code, such as 600519", "输入 A 股名称或代码，例如 600519")
        case .forex: return tr("No currency pairs", "暂无外汇货币对")
        case .crypto: return tr("Add a CoinGecko key to load cryptocurrencies", "添加 CoinGecko 密钥同步代币")
        case .all: return tr("Search for a stock or add a CoinGecko key to load cryptocurrencies", "输入股票名称或代码，或添加 CoinGecko 密钥同步代币")
        }
    }

    private func searchStocks(_ term: String) async {
        remote = []
        stockError = nil
        searching = !term.isEmpty
        guard !term.isEmpty else { return }
        do {
            let matches = try await Stocks.search(term)
            guard !Task.isCancelled, stockQuery == term else { return }
            store.loadNames(for: matches)
            remote = matches
        } catch {
            guard !Task.isCancelled else { return }
            stockError = tr("Stock search failed. Try again later.", "股票搜索失败，可稍后重试")
        }
        searching = false
    }
    @State private var limit = 150
    @State private var worker = CatalogSearch()

    private struct Filter: Equatable {
        let query: String
        let language: AppLanguage
        let revision: Int
        let selected: [String]?
    }

    private var filter: Filter {
        Filter(query: search, language: LanguageSettings.shared.resolved, revision: store.revision, selected: selectedOnly ? store.choices.menu : nil)
    }

    private func update(_ request: Filter) async {
        let list = request.selected?.map(store.coin) ?? store.coins
        guard let matches = try? await worker.filter(request.query, coins: list, order: store.order,
                                                     rankings: store.rankings,
                                                     catalogRevision: request.selected == nil ? request.revision : nil),
              !Task.isCancelled, request == filter else { return }
        limit = 150
        local = matches
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Label("CoinGecko", systemImage: "key").font(.headline)
                if store.vaultError != nil {
                    Text(tr("Keychain unavailable", "钥匙串未解锁")).foregroundStyle(.orange)
                } else if let first = store.accounts.first {
                    Text(store.accounts.count == 1 ? "\(first.plan.rawValue)  \(first.masked)" : tr("\(store.accounts.count) keys · Round robin", "\(store.accounts.count) 把密钥 · 轮询"))
                        .foregroundStyle(.secondary)
                }
                Spacer()
                Link(tr("Get API Key ↗", "获取 API Key ↗"), destination: URL(string: "https://www.coingecko.com/en/api")!)
                Button(tr("Manage Keys…", "管理密钥…")) { managingKeys = true }
                    .buttonStyle(.borderedProminent)
            }.sheet(isPresented: $managingKeys) { KeyManager(store: store) }
            HStack {
                Picker(tr("Refresh interval", "刷新间隔"), selection: $store.choices.seconds) {
                    ForEach(Choices.intervals, id: \.self) { seconds in
                        Text(Choices.intervalLabel(seconds)).tag(seconds)
                    }
                }.fixedSize()
                Spacer()
                Picker(tr("Language", "语言"), selection: Binding(
                    get: { LanguageSettings.shared.preference },
                    set: { LanguageSettings.shared.preference = $0 }
                )) {
                    Text(tr("System Default", "跟随系统")).tag(AppLanguage.system)
                    Text("English").tag(AppLanguage.english)
                    Text("简体中文").tag(AppLanguage.chinese)
                }.fixedSize()
            }
            HStack {
                LoginItem()
                Spacer()
                Picker(tr("Menu bar symbols", "菜单栏符号"), selection: $store.appearance.style) {
                    ForEach(SymbolStyle.allCases, id: \.self) { Text($0.title).tag($0) }
                }.fixedSize()
                Spacer()
                Picker(tr("Font size", "字号"), selection: $store.appearance.size) {
                    ForEach(10...14, id: \.self) { Text("\($0) pt") }
                }.fixedSize()
                Toggle(tr("Bold", "加粗"), isOn: $store.appearance.bold).toggleStyle(.checkbox)
            }
            if let error = store.catalogError ?? store.priceError ?? store.rankError {
                Text(error).foregroundStyle(.orange).font(.callout)
            }
            Divider()
            HStack {
                Text(tr("Watchlist", "自选")).font(.headline)
                Text(tr("\(store.coins.count.formatted()) coins", "\(store.coins.count) 种代币")).foregroundStyle(.secondary)
                if store.ranking || store.syncing {
                    ProgressView().controlSize(.small).help(tr("Syncing coins or rankings", "正在同步代币或排名"))
                }
                Button { store.sync() } label: { Image(systemName: "arrow.clockwise") }
                    .buttonStyle(.borderless).disabled(store.syncing || store.rotation == nil).help(tr("Refresh coin list", "重新同步代币列表"))
                Spacer()
                Picker(tr("Sort", "排序"), selection: $store.order) {
                    ForEach(CoinOrder.allCases, id: \.self) { Text($0.label).tag($0) }
                }.fixedSize()
                Picker(tr("Filter", "筛选"), selection: $selectedOnly) {
                    Text(tr("All", "全部")).tag(false)
                    Text(tr("Selected (\(store.choices.menu.count))", "已选 (\(store.choices.menu.count))")).tag(true)
                }.labelsHidden().pickerStyle(.segmented).frame(width: 196)
            }
            HStack {
                SearchInput(query: $search)
                if searching { ProgressView().controlSize(.small) }
                Picker(tr("Source", "来源"), selection: $source) {
                    ForEach(SearchSource.allCases, id: \.self) { Text($0.title).tag($0) }
                }
                .frame(width: 184)
                .help(tr("Crypto, Forex and Selected searches stay on this Mac. Stock searches go to Tencent Finance.", "加密货币、外汇和已选仅在本机搜索。股票搜索会查询腾讯行情"))
                .onChange(of: source) { limit = 150 }
            }.task(id: stockQuery) { await searchStocks(stockQuery) }
            if let stockError { Text(stockError).font(.caption).foregroundStyle(.orange) }
            let matches = results
            Table(matches.prefix(limit)) {
                TableColumn(tr("Symbol / Name", "代码 / 名称")) { coin in
                    Button {
                        selection(for: coin).wrappedValue.toggle()
                    } label: {
                        HStack {
                            Text(coin.displaySymbol).bold().frame(width: 72, alignment: .leading)
                            VStack(alignment: .leading) {
                                Text(coin.displayName)
                                Text(coin.detail).font(.caption).foregroundStyle(.secondary)
                            }
                        }
                        .lineLimit(1)
                        .padding(.vertical, 3)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityHint(tr("Toggle watchlist membership", "切换下拉菜单中的显示状态"))
                }
                TableColumn(tr("Source", "来源")) { coin in
                    Text(coin.source).lineLimit(1)
                }.width(96)
                TableColumn(tr("Watchlist", "下拉菜单")) { coin in
                    Toggle(coin.displayName, isOn: selection(for: coin))
                        .labelsHidden().toggleStyle(.checkbox).padding(.leading, 8)
                }.width(94)
            }.border(.separator).overlay {
                if matches.isEmpty && !store.syncing && !searching && stockError == nil {
                    Text(emptyMessage)
                        .foregroundStyle(.secondary)
                }
            }
            .task(id: filter) { await update(filter) }
            if matches.count > limit {
                Button(tr("Show more (\(limit) of \(matches.count))", "显示更多（已显示 \(limit) / \(matches.count)）")) { limit += 150 }
                    .buttonStyle(.link)
            }
            Text(source == .forex
                 ? tr("fxapi.app · Rates may be delayed. Change is relative to the previous UTC day.", "fxapi.app · 汇率可能延迟，涨跌幅相对前一日（UTC）参考价。")
                 : tr("Click a name or checkbox to add it to your watchlist. Tencent stock quotes may be delayed.", "点击名称或勾选框加入自选。股票由腾讯行情提供，报价可能延迟。"))
                .font(.caption).foregroundStyle(.secondary)
        }.padding(20).frame(width: 704, height: 650)
            .environment(\.locale, LanguageSettings.shared.locale)
            .onAppear { store.refreshExpiredOrder() }
    }

    private func selection(for coin: Coin) -> Binding<Bool> {
        Binding(
            get: { store.choices.menu.contains(coin.id) },
            set: { store.choices.select(coin, enabled: $0) }
        )
    }

}

// Only this view observes individual keystrokes.
private struct SearchInput: View {
    @Binding var query: String
    @State private var input = ""

    var body: some View {
        TextField(tr("Search by name or symbol, e.g. BTC, AAPL, USD/CNY", "搜索代币、股票或外汇，如 BTC、AAPL、USD/CNY"), text: $input)
            .textFieldStyle(.roundedBorder)
            .onSubmit { query = input }
            .task(id: input) {
                if !input.isEmpty { try? await Task.sleep(for: .milliseconds(300)) }
                guard !Task.isCancelled else { return }
                query = input
            }
    }
}
