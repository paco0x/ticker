import SwiftUI

struct Panel: View {
    let store: Store
    let preferences: () -> Void

    var body: some View {
        VStack(spacing: 12) {
            HStack {
                Label("CoinTicker", systemImage: "chart.line.uptrend.xyaxis").font(.headline)
                Spacer()
                if store.choices.menu.count > 1 {
                    Menu {
                        Button("按首字母排列") { store.sortMenu(.symbol) }
                        Button(store.choices.byMarketCap ? "✓ 按美元市值排列" : "按美元市值排列") { store.sortMenu(.market) }
                        Button(store.choices.customOrder || store.choices.byMarketCap ? "跟随设置排序" : "✓ 跟随设置排序") {
                            store.choices.followCatalog()
                        }
                    } label: {
                        Label("排序", systemImage: "arrow.up.arrow.down")
                    }.menuStyle(.borderlessButton).fixedSize()
                }
                if store.fetching {
                    ProgressView().controlSize(.small)
                } else if let date = store.updated {
                    Text(date, style: .time).foregroundStyle(.secondary)
                }
                Button { store.refresh() } label: { Image(systemName: "arrow.clockwise") }
                    .buttonStyle(.borderless).help("刷新价格")
                    .disabled(store.fetching || store.choices.menu.isEmpty)
            }
            Divider()
            if store.choices.menu.isEmpty || (store.account == nil && store.choices.stocks.isEmpty) {
                Button("打开设置，添加股票或代币", action: preferences).buttonStyle(.borderedProminent)
                    .padding(.vertical)
            } else {
                HStack {
                    Text("拖动排序 · 点击切换菜单栏显示")
                    Spacer()
                    Text("价格")
                    Text("涨跌幅").frame(width: 66, alignment: .trailing)
                }.font(.caption).foregroundStyle(.secondary)
                ScrollView {
                    LazyVStack(spacing: 0) {
                        ForEach(store.menuCoins) { coin in
                            let id = coin.id
                            QuoteRow(coin: coin, quote: store.quotes[id],
                                     pinned: store.choices.bar.contains(id),
                                     toggle: { store.choices.toggleBar(id) },
                                     move: { store.move($0, to: id) })
                                .contentShape(Rectangle())
                                .contextMenu {
                                    Text("\(coin.displaySymbol) · \(coin.source)")
                                    if let cap = coin.marketCapUSD(store.quotes[id], rates: store.rates) {
                                        Text("市值约 " + cap.formatted(.currency(code: "USD").precision(.fractionLength(0))))
                                        if coin.currencyCode != "USD" { Text("汇率日期 " + store.rates.date) }
                                    } else {
                                        Text("美元市值暂无数据")
                                    }
                                    Divider()
                                    Button(role: .destructive) {
                                        store.choices.select(coin, enabled: false)
                                    } label: {
                                        Label("从下拉菜单移除", systemImage: "minus.circle")
                                    }
                                }
                        }
                    }
                }.frame(height: CGFloat(min(14, store.choices.menu.count)) * 26)
            }
            if let warning = store.rateWarning, !store.choices.customOrder,
               store.choices.byMarketCap || store.order == .market,
               store.choices.stocks.values.contains(where: { $0.currencyCode != "USD" }) {
                Text(warning).font(.caption).foregroundStyle(.orange)
            }
            if let error = store.priceError ?? store.catalogError {
                Text(error).font(.callout).foregroundStyle(.orange).fixedSize(horizontal: false, vertical: true)
            }
            Divider()
            HStack {
                Button(action: preferences) { Label("设置", systemImage: "gearshape") }.keyboardShortcut(",")
                Spacer()
                Link("CoinGecko", destination: URL(string: "https://www.coingecko.com")!).font(.caption)
                Spacer()
                Button("退出") { NSApp.terminate(nil) }.keyboardShortcut("q")
            }.buttonStyle(.borderless)
        }.padding(12).frame(width: 456)
    }
}

struct QuoteRow: View {
    let coin: Coin
    let quote: Quote?

    let pinned: Bool
    let toggle: () -> Void
    let move: (String) -> Bool
    @State private var targeted = false
    @State private var hovered = false

    private var color: Color {
        guard let change = quote?.change, change != 0 else { return .primary }
        return change > 0 ? .green : .red
    }

    var body: some View {
        HStack(spacing: 2) {
            Image(systemName: "line.3.horizontal")
                .foregroundStyle(.secondary)
                .frame(width: 22, height: 26)
                .contentShape(Rectangle())
                .draggable("CoinTicker:" + coin.id) {
                    Text(coin.displaySymbol).padding(6).background(.regularMaterial)
                }
                .help("拖到目标行调整顺序")
            Button(action: toggle) {
                HStack(spacing: 6) {
                    Image(systemName: "checkmark").font(.system(size: 11, weight: .bold))
                        .opacity(pinned ? 1 : 0).frame(width: 14)
                    Text(coin.displaySymbol).fontWeight(.medium).frame(width: 60, alignment: .leading)
                    Text(coin.rowName).frame(maxWidth: .infinity, alignment: .leading)
                    Text(coin.display(quote))
                        .fontWeight(.semibold).foregroundStyle(color)
                        .frame(width: 100, alignment: .trailing)
                    Text(quote?.change.map { String(format: "%+.1f%%", $0) } ?? "—")
                        .foregroundStyle(color).frame(width: 66, alignment: .trailing)
                }
                .font(.system(size: 12, design: .monospaced)).lineLimit(1)
                .padding(.horizontal, 5).frame(height: 26)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityValue(pinned ? "已在菜单栏显示" : "未在菜单栏显示")
            .help("\(coin.source) · \(coin.rowName) · \(coin.exchange == nil ? price(quote?.value) : coin.display(quote)) \(quote?.timestamp ?? "")")
        }
        .background(Color.accentColor.opacity(targeted ? 0.32 : hovered ? 0.14 : 0), in: RoundedRectangle(cornerRadius: 5))
        .onHover { hovered = $0 }
        .dropDestination(for: String.self) { items, _ in
            guard let token = items.first, token.hasPrefix("CoinTicker:") else { return false }
            return move(String(token.dropFirst("CoinTicker:".count)))
        } isTargeted: { targeted = $0 }
    }
}
