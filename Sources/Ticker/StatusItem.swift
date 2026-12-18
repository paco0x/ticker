import SwiftUI

@main
@MainActor
final class TickerApp: NSObject, NSApplicationDelegate, NSPopoverDelegate {
    static func main() {
        let app = NSApplication.shared
        let delegate = TickerApp()
        app.delegate = delegate
        app.setActivationPolicy(.accessory)
        withExtendedLifetime(delegate) { app.run() }
    }

    private lazy var store = Store()
    private lazy var item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    private let popover = NSPopover()
    private var localMonitor: Any?
    private var globalMonitor: Any?
    private lazy var settings: NSWindow = {
        let window = NSWindow(contentViewController: NSHostingController(rootView: Preferences(store: store)))
        window.title = "Ticker 设置"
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
        appMenu.addItem(withTitle: "退出 Ticker", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        let edit = NSMenu(title: "编辑")
        menu.addItem(withTitle: "", action: nil, keyEquivalent: "").submenu = edit
        edit.addItem(withTitle: "剪切", action: #selector(NSText.cut(_:)), keyEquivalent: "x")
        edit.addItem(withTitle: "复制", action: #selector(NSText.copy(_:)), keyEquivalent: "c")
        edit.addItem(withTitle: "粘贴", action: #selector(NSText.paste(_:)), keyEquivalent: "v")
        edit.addItem(withTitle: "全选", action: #selector(NSText.selectAll(_:)), keyEquivalent: "a")
        NSApp.mainMenu = menu

        popover.behavior = .applicationDefined
        popover.animates = false
        popover.delegate = self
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
                                                accessibilityDescription: "Ticker") : nil
        button.attributedTitle = NSAttributedString(string: title, attributes: [.font: font])
        button.imagePosition = title.isEmpty ? .imageOnly : .noImage
    }

    @objc private func togglePanel() {
        guard let button = item.button else { return }
        if popover.isShown { popover.performClose(nil) }
        else {
            button.window?.layoutIfNeeded()
            popover.show(relativeTo: button.bounds, of: button, preferredEdge: .minY)
        }
    }

    func popoverShouldDetach(_ popover: NSPopover) -> Bool { false }

    func popoverDidShow(_ notification: Notification) {
        guard let window = popover.contentViewController?.view.window else { return }
        window.isMovable = false
        window.isMovableByWindowBackground = false
        positionIfNeeded()
        NotificationCenter.default.addObserver(self, selector: #selector(positionIfNeeded),
            name: NSWindow.didResizeNotification, object: window)
        NotificationCenter.default.addObserver(self, selector: #selector(positionIfNeeded),
            name: NSWindow.didMoveNotification, object: window)
        let mouse: NSEvent.EventTypeMask = [.leftMouseDown, .rightMouseDown, .otherMouseDown]
        globalMonitor = NSEvent.addGlobalMonitorForEvents(matching: mouse) { [weak self] _ in
            self?.popover.performClose(nil)
        }
        localMonitor = NSEvent.addLocalMonitorForEvents(matching: mouse.union(.keyDown)) { [weak self] event in
            guard let self, self.popover.isShown else { return event }
            if event.type == .keyDown {
                if event.keyCode == 53 {
                    self.popover.performClose(nil)
                    return nil
                }
                return event
            }
            let target = event.window
            let panel = self.popover.contentViewController?.view.window
            // Sort and context menus may have their own AppKit windows.
            if let target, target === panel || target.parent === panel ||
                target.level.rawValue >= NSWindow.Level.popUpMenu.rawValue { return event }
            if let button = self.item.button, target === button.window,
               button.bounds.contains(button.convert(event.locationInWindow, from: nil)),
               event.type == .leftMouseDown { return event }
            self.popover.performClose(nil)
            return event
        }
    }

    @objc private func positionIfNeeded() {
        guard let button = item.button, let bar = button.window, let screen = bar.screen,
              let panel = popover.contentViewController?.view.window else { return }
        let anchor = bar.convertToScreen(button.convert(button.bounds, to: nil))
        let origin = PanelPlacement.origin(frame: panel.frame, anchor: anchor, visible: screen.visibleFrame)
        if panel.frame.origin != origin { panel.setFrameOrigin(origin) }
    }

    func popoverDidClose(_ notification: Notification) {
        if let localMonitor { NSEvent.removeMonitor(localMonitor) }
        if let globalMonitor { NSEvent.removeMonitor(globalMonitor) }
        localMonitor = nil
        globalMonitor = nil
        NotificationCenter.default.removeObserver(self, name: NSWindow.didResizeNotification, object: nil)
        NotificationCenter.default.removeObserver(self, name: NSWindow.didMoveNotification, object: nil)
    }

    func applicationDidChangeScreenParameters(_ notification: Notification) {
        if popover.isShown { popover.performClose(nil) }
    }
}

enum PanelPlacement {
    static func origin(frame: CGRect, anchor: CGRect, visible: CGRect) -> CGPoint {
        let top = min(anchor.minY, visible.maxY)
        let x = max(visible.minX, min(frame.minX, visible.maxX - frame.width))
        let y = min(top - frame.height, max(visible.minY, frame.minY))
        return CGPoint(x: x, y: y)
    }
}
