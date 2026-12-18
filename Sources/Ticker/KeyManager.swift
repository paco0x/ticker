import SwiftUI

struct KeyManager: View {
    let store: Store
    @Environment(\.dismiss) private var dismiss
    @State private var input = ""
    @State private var plan = Plan.demo
    @State private var revealed: Int?
    @State private var removing: Int?
    @State private var error: String?

    private var trimmed: String { input.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Label("CoinGecko API Key", systemImage: "key").font(.headline)
                Spacer()
                Button(tr("Done", "完成")) { dismiss() }.keyboardShortcut(.cancelAction)
            }
            Text(tr("Add any mix of Demo and Pro keys. Each request uses the next key in the list.", "可添加多把同套餐密钥，也可混用 Demo 和 Pro。每次请求按顺序轮换。"))
                .font(.callout).foregroundStyle(.secondary)
            if let issue = store.vaultError {
                Text(issue).foregroundStyle(.orange)
                Button(tr("Retry Keychain Access", "重新读取钥匙串")) { store.retryVault() }
            } else {
                ScrollView {
                    VStack(spacing: 8) {
                        ForEach(store.accounts.indices, id: \.self) { index in
                            let account = store.accounts[index]
                            HStack {
                                Text(account.plan.rawValue).frame(width: 48, alignment: .leading)
                                Text(verbatim: revealed == index ? account.key : account.masked)
                                    .font(.system(.body, design: .monospaced))
                                    .textSelection(.enabled).privacySensitive()
                                    .fixedSize(horizontal: false, vertical: true)
                                Spacer()
                                Button { revealed = revealed == index ? nil : index } label: {
                                    Image(systemName: revealed == index ? "eye.slash" : "eye")
                                }.help(revealed == index ? tr("Hide key", "隐藏密钥") : tr("Show full key", "显示完整密钥"))
                                Button(tr("Remove", "移除")) { revealed = nil; removing = index }
                            }.padding(8).background(.quaternary, in: RoundedRectangle(cornerRadius: 8))
                        }
                    }
                }.frame(height: min(220, CGFloat(store.accounts.count) * 58))
                HStack {
                    Picker(tr("Plan", "套餐"), selection: $plan) {
                        ForEach(Plan.allCases, id: \.self) { Text($0.rawValue).tag($0) }
                    }.labelsHidden().frame(width: 96)
                    SecureField(tr("Enter a new API key", "输入新的 API Key"), text: $input).onSubmit { add() }
                    Button(tr("Add", "添加")) { add() }.disabled(trimmed.isEmpty).buttonStyle(.borderedProminent)
                }
                if let error { Text(error).foregroundStyle(.orange) }
            }
        }
        .padding(20).frame(width: 560)
        .alert(tr("Remove this API key from Keychain?", "从钥匙串移除这把密钥？"), isPresented: Binding(
            get: { removing != nil }, set: { if !$0 { removing = nil } }
        ), presenting: removing) { index in
            Button(tr("Cancel", "取消"), role: .cancel) {}
            Button(tr("Remove", "移除"), role: .destructive) {
                var items = store.accounts
                guard items.indices.contains(index) else { return }
                items.remove(at: index)
                save(items)
            }
        }
        .onReceive(NotificationCenter.default.publisher(for: NSApplication.didResignActiveNotification)) { _ in
            revealed = nil
        }
        .onReceive(NotificationCenter.default.publisher(for: NSWindow.willCloseNotification)) { _ in
            revealed = nil
        }
        .onDisappear { revealed = nil; input = "" }
    }

    private func add() {
        guard !trimmed.isEmpty else { return }
        guard trimmed.utf8.allSatisfy({ (33...126).contains($0) }) else {
            error = tr("Check the key for spaces or invalid characters.", "请检查密钥是否包含空格或无效字符")
            return
        }
        save(store.accounts + [Account(plan: plan, key: trimmed)])
    }

    private func save(_ items: [Account]) {
        do {
            try store.saveKeys(items)
            revealed = nil
            input = ""
            error = nil
        } catch { self.error = error.localizedDescription }
    }
}
