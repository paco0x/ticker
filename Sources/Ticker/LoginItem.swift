import SwiftUI
import ServiceManagement

struct LoginItem: View {
    @State private var status = SMAppService.mainApp.status
    @State private var failure: String?

    var body: some View {
        VStack(alignment: .leading) {
            Toggle(tr("Launch at login", "登录时自动启动"), isOn: Binding(
                get: { status == .enabled },
                set: { setEnabled($0) }
            )).toggleStyle(.switch).controlSize(.small)
            if status == .requiresApproval {
                Button(tr("Allow in Login Items", "前往登录项允许")) { SMAppService.openSystemSettingsLoginItems() }
                    .buttonStyle(.link)
            }
        }
        .onAppear { status = SMAppService.mainApp.status }
        .onReceive(NotificationCenter.default.publisher(for: NSApplication.didBecomeActiveNotification)) { _ in
            status = SMAppService.mainApp.status
        }
        .alert(tr("Could not update login item", "无法更改登录项"), isPresented: Binding(
            get: { failure != nil },
            set: { if !$0 { failure = nil } }
        )) {
            Button(tr("Open System Settings", "打开系统设置")) { SMAppService.openSystemSettingsLoginItems() }
            Button(tr("OK", "好"), role: .cancel) {}
        } message: { Text(failure ?? "") }
    }

    private func setEnabled(_ enabled: Bool) {
        let service = SMAppService.mainApp
        defer { status = service.status }
        do {
            if enabled {
                if service.status == .requiresApproval { SMAppService.openSystemSettingsLoginItems() }
                else { try service.register() }
            } else { try service.unregister() }
        } catch { failure = error.localizedDescription }
    }
}
