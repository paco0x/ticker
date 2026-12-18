import SwiftUI

struct Preferences: View {
    @Bindable var store: Store
    @State private var key = ""
    @State private var plan = Plan.demo
    @State private var search = ""
    @State private var selectedOnly = false

    var trimmed: String { key.trimmingCharacters(in: .whitespacesAndNewlines) }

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
        if source == .crypto { return local }
        let stocks = remote.map { $0.named(using: store.usNames, fallback: store.quotes[$0.id]?.englishName) }
        if source == .all { return Coin.combined(local: local, remote: stocks, query: stockQuery) }
        if stockQuery.isEmpty { return store.menuCoins.filter(source.includes) }
        return stocks.filter(source.includes)
    }

    private var emptyMessage: String {
        if !search.isEmpty { return "未找到匹配项" }
        if selectedOnly { return "该来源暂无自选" }
        switch source {
        case .us: return "输入美股名称或代码，例如 AAPL"
        case .hk: return "输入港股名称或代码，例如 00700"
        case .mainland: return "输入 A 股名称或代码，例如 600519"
        case .crypto: return "添加 CoinGecko 密钥同步代币"
        case .all: return "输入股票名称或代码，或添加 CoinGecko 密钥同步代币"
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
            stockError = "股票搜索失败，可稍后重试"
        }
        searching = false
    }
    @State private var limit = 150
    @State private var worker = CatalogSearch()

    private struct Filter: Equatable {
        let query: String
        let revision: Int
        let selected: [String]?
    }

    private var filter: Filter {
        Filter(query: search, revision: store.revision, selected: selectedOnly ? store.choices.menu : nil)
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
                if let account = store.account {
                    Text("\(account.plan.rawValue) 密钥已保存").font(.caption).foregroundStyle(.secondary)
                    Button("移除") { store.save(nil); key = "" }.buttonStyle(.link)
                }
                Spacer()
                Link("获取 API Key ↗", destination: URL(string: "https://www.coingecko.com/en/api")!)
            }
            HStack {
                Picker("套餐", selection: $plan) {
                    ForEach(Plan.allCases, id: \.self) { Text($0.rawValue) }
                }.labelsHidden().frame(width: 90)
                SecureField(store.account == nil ? "CoinGecko API Key" : "输入新密钥以替换", text: $key)
                    .onSubmit { save() }
                Button("保存并同步") { save() }.disabled(trimmed.isEmpty).buttonStyle(.borderedProminent)
            }
            HStack {
                Picker("刷新间隔", selection: $store.choices.seconds) {
                    ForEach([30, 60, 120, 300, 600, 900, 1800, 3600], id: \.self) { seconds in
                        Text(seconds < 60 ? "30 秒" : "\(seconds / 60) 分钟").tag(seconds)
                    }
                }.fixedSize()
                Spacer()
                LoginItem()
            }
            HStack {
                Picker("菜单栏符号", selection: $store.appearance.style) {
                    Text("简写  ₿  Ξ  S").tag(SymbolStyle.short)
                    Text("首字母  B  E  S").tag(SymbolStyle.initial)
                    Text("完整  BTC  ETH").tag(SymbolStyle.ticker)
                }.fixedSize()
                Spacer()
                Picker("字号", selection: $store.appearance.size) {
                    ForEach(10...14, id: \.self) { Text("\($0) pt") }
                }.fixedSize()
                Toggle("加粗", isOn: $store.appearance.bold).toggleStyle(.checkbox)
            }
            if let error = store.catalogError ?? store.priceError ?? store.rankError {
                Text(error).foregroundStyle(.orange).font(.callout)
            }
            Divider()
            HStack {
                Text("自选").font(.headline)
                Text("\(store.coins.count) 种代币").foregroundStyle(.secondary)
                if store.ranking || store.syncing {
                    ProgressView().controlSize(.small).help("正在同步代币或排名")
                }
                Button { store.sync() } label: { Image(systemName: "arrow.clockwise") }
                    .buttonStyle(.borderless).disabled(store.syncing || store.account == nil).help("重新同步代币列表")
                Spacer()
                Picker("排序", selection: $store.order) {
                    ForEach(CoinOrder.allCases, id: \.self) { Text($0.label).tag($0) }
                }.fixedSize()
                Picker("筛选", selection: $selectedOnly) {
                    Text("全部").tag(false)
                    Text("已选 (\(store.choices.menu.count))").tag(true)
                }.labelsHidden().pickerStyle(.segmented).frame(width: 180)
            }
            HStack {
                SearchInput(query: $search)
                if searching { ProgressView().controlSize(.small) }
                Picker("来源", selection: $source) {
                    ForEach(SearchSource.allCases, id: \.self) { Text($0.rawValue).tag($0) }
                }
                .frame(width: 148)
                .help("选加密货币或查看已选时只在本机搜索，其他来源会向腾讯行情查询股票")
                .onChange(of: source) { limit = 150 }
            }.task(id: stockQuery) { await searchStocks(stockQuery) }
            if let stockError { Text(stockError).font(.caption).foregroundStyle(.orange) }
            let matches = results
            Table(matches.prefix(limit)) {
                TableColumn("代码 / 名称") { coin in
                    Button {
                        selection(for: coin).wrappedValue.toggle()
                    } label: {
                        HStack {
                            Text(coin.displaySymbol).bold().frame(width: 72, alignment: .leading)
                            VStack(alignment: .leading) {
                                Text(coin.name)
                                Text(coin.exchange == nil ? coin.id : (coin.exchange == .hk ? coin.symbol + " · " : "") + "腾讯行情 · " + coin.currency).font(.caption).foregroundStyle(.secondary)
                            }
                        }
                        .lineLimit(1)
                        .padding(.vertical, 3)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityHint("切换下拉菜单中的显示状态")
                }
                TableColumn("来源") { coin in
                    Text(coin.source).lineLimit(1)
                }.width(90)
                TableColumn("下拉菜单") { coin in
                    Toggle(coin.name, isOn: selection(for: coin))
                        .labelsHidden().toggleStyle(.checkbox).padding(.leading, 8)
                }.width(80)
            }.border(.separator).overlay {
                if matches.isEmpty && !store.syncing && !searching && stockError == nil {
                    Text(emptyMessage)
                        .foregroundStyle(.secondary)
                }
            }
            .task(id: filter) { await update(filter) }
            if matches.count > limit {
                Button("显示更多（已显示 \(limit) / \(matches.count)）") { limit += 150 }
                    .buttonStyle(.link)
            }
            Text("点击名称或勾选框加入自选。股票由腾讯行情提供，报价可能延迟。")
                .font(.caption).foregroundStyle(.secondary)
        }.padding(20).frame(width: 660, height: 640)
            .onAppear { plan = store.account?.plan ?? .demo; store.refreshExpiredOrder() }
    }

    private func selection(for coin: Coin) -> Binding<Bool> {
        Binding(
            get: { store.choices.menu.contains(coin.id) },
            set: { store.choices.select(coin, enabled: $0) }
        )
    }

    func save() {
        guard !trimmed.isEmpty else { return }
        store.save(Account(plan: plan, key: trimmed))
        if store.catalogError == nil { key = "" }
    }
}

// Only this view observes individual keystrokes.
private struct SearchInput: View {
    @Binding var query: String
    @State private var input = ""

    var body: some View {
        TextField("搜索代币或股票，如 BTC、AAPL、00700、茅台", text: $input)
            .textFieldStyle(.roundedBorder)
            .onSubmit { query = input }
            .task(id: input) {
                if !input.isEmpty { try? await Task.sleep(for: .milliseconds(300)) }
                guard !Task.isCancelled else { return }
                query = input
            }
    }
}
