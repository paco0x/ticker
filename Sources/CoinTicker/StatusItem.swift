import SwiftUI

@main
@MainActor
final class CoinTickerApp: NSObject, NSApplicationDelegate {
    static func main() {
        let app = NSApplication.shared
        let delegate = CoinTickerApp()
        app.delegate = delegate
        app.setActivationPolicy(.accessory)
        withExtendedLifetime(delegate) { app.run() }
    }

    private lazy var store = Store()
    private lazy var item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    private let popover = NSPopover()
    private lazy var settings: NSWindow = {
        let window = NSWindow(contentViewController: NSHostingController(rootView: Preferences(store: store)))
        window.title = "CoinTicker 设置"
        window.styleMask = [.titled, .closable, .miniaturizable]
        window.isReleasedWhenClosed = false
        window.center()
        return window
    }()

    func applicationDidFinishLaunching(_ notification: Notification) {
        let menu = NSMenu()
        let appMenu = NSMenu()
        menu.addItem(withTitle: "", action: nil, keyEquivalent: "").submenu = appMenu
        appMenu.addItem(withTitle: "关闭窗口", action: #selector(NSWindow.performClose(_:)), keyEquivalent: "w")
        appMenu.addItem(withTitle: "退出 CoinTicker", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        let edit = NSMenu(title: "编辑")
        menu.addItem(withTitle: "", action: nil, keyEquivalent: "").submenu = edit
        edit.addItem(withTitle: "剪切", action: #selector(NSText.cut(_:)), keyEquivalent: "x")
        edit.addItem(withTitle: "复制", action: #selector(NSText.copy(_:)), keyEquivalent: "c")
        edit.addItem(withTitle: "粘贴", action: #selector(NSText.paste(_:)), keyEquivalent: "v")
        edit.addItem(withTitle: "全选", action: #selector(NSText.selectAll(_:)), keyEquivalent: "a")
        NSApp.mainMenu = menu

        popover.behavior = .transient
        popover.contentViewController = NSHostingController(rootView: Panel(store: store) { [weak self] in
            guard let self else { return }
            popover.performClose(nil)
            NSApp.activate(ignoringOtherApps: true)
            settings.makeKeyAndOrderFront(nil)
        })
        item.button?.target = self
        item.button?.action = #selector(togglePanel)
        updateTitle()
    }

    private func updateTitle() {
        guard let button = item.button else { return }
        let (title, appearance) = withObservationTracking {
            (store.title, store.appearance)
        } onChange: { [weak self] in
            Task { @MainActor in self?.updateTitle() }
        }
        let font = NSFont.monospacedDigitSystemFont(ofSize: CGFloat(appearance.size),
                                                    weight: appearance.bold ? .bold : .regular)
        button.image = title.isEmpty ? NSImage(systemSymbolName: "chart.line.uptrend.xyaxis",
                                                accessibilityDescription: "CoinTicker") : nil
        button.attributedTitle = NSAttributedString(string: title, attributes: [.font: font])
        button.imagePosition = title.isEmpty ? .imageOnly : .noImage
    }

    @objc private func togglePanel() {
        guard let button = item.button else { return }
        if popover.isShown { popover.performClose(nil) }
        else { popover.show(relativeTo: button.bounds, of: button, preferredEdge: .minY) }
    }
}
