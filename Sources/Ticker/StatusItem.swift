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
    private var primaryClicks = PrimaryClickTracker()
    private var localMonitor: Any?
    private var globalMonitor: Any?
    private lazy var settings: NSWindow = {
        let window = NSWindow(contentViewController: NSHostingController(rootView: Preferences(store: store)))
        window.title = tr("Ticker Settings", "Ticker 设置")
        window.styleMask = [.titled, .closable, .miniaturizable]
        window.isReleasedWhenClosed = false
        window.center()
        return window
    }()

    private func installMenus() {
        let menu = NSMenu()
        let appMenu = NSMenu()
        menu.addItem(withTitle: "", action: nil, keyEquivalent: "").submenu = appMenu
        appMenu.addItem(withTitle: tr("Close Window", "关闭窗口"), action: #selector(NSWindow.performClose(_:)), keyEquivalent: "w")
        appMenu.addItem(withTitle: tr("Quit Ticker", "退出 Ticker"), action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        let edit = NSMenu(title: tr("Edit", "编辑"))
        menu.addItem(withTitle: "", action: nil, keyEquivalent: "").submenu = edit
        edit.addItem(withTitle: tr("Cut", "剪切"), action: #selector(NSText.cut(_:)), keyEquivalent: "x")
        edit.addItem(withTitle: tr("Copy", "复制"), action: #selector(NSText.copy(_:)), keyEquivalent: "c")
        edit.addItem(withTitle: tr("Paste", "粘贴"), action: #selector(NSText.paste(_:)), keyEquivalent: "v")
        edit.addItem(withTitle: tr("Select All", "全选"), action: #selector(NSText.selectAll(_:)), keyEquivalent: "a")
        NSApp.mainMenu = menu
    }

    private func observeLanguage() {
        withObservationTracking {
            _ = LanguageSettings.shared.resolved
        } onChange: { [weak self] in
            Task { @MainActor in
                guard let self else { return }
                self.installMenus()
                self.settings.title = tr("Ticker Settings", "Ticker 设置")
                self.observeLanguage()
            }
        }
    }

    func applicationDidFinishLaunching(_ notification: Notification) {
        installMenus()
        observeLanguage()
        NotificationCenter.default.addObserver(self, selector: #selector(systemLocaleChanged),
            name: NSLocale.currentLocaleDidChangeNotification, object: nil)

        popover.behavior = .applicationDefined
        popover.animates = false
        popover.delegate = self
        item.button?.target = self
        item.button?.action = #selector(statusClick)
        item.button?.sendAction(on: [.leftMouseDown, .rightMouseDown])
        updateTitle()
    }

    @objc private func systemLocaleChanged() {
        LanguageSettings.shared.systemDidChange()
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

    @objc private func statusClick() {
        guard let button = item.button else { return }
        let event = NSApp.currentEvent
        let secondary = event?.type == .rightMouseDown ||
            (event?.type == .leftMouseDown && event?.modifierFlags.contains(.control) == true)
        if !secondary, let event, event.type == .leftMouseDown,
           !primaryClicks.claim(event.timestamp) { return }
        switch StatusClick.action(secondary: secondary, shown: popover.isShown) {
        case .shortcuts:
            if popover.isShown { popover.performClose(nil) }
            quickMenu().popUp(positioning: nil, at: NSPoint(x: button.bounds.minX, y: button.bounds.maxY),
                              in: button)
        case .close:
            popover.performClose(nil)
        case .open:
            button.window?.layoutIfNeeded()
            let screen = statusScreen(for: button)
            let height = screen?.visibleFrame.height ?? 800
            popover.contentViewController = NSHostingController(rootView: Panel(store: store, screenHeight: height) { [weak self] in
                self?.openSettings()
            })
            popover.show(relativeTo: button.bounds, of: button, preferredEdge: .minY)
        }
    }

    @objc private func openSettings() {
        if popover.isShown { popover.performClose(nil) }
        NSApp.activate(ignoringOtherApps: true)
        settings.makeKeyAndOrderFront(nil)
    }

    private func quickMenu() -> NSMenu {
        let menu = NSMenu()
        menu.autoenablesItems = false
        @discardableResult
        func add(_ title: String, _ action: Selector, to parent: NSMenu, checked: Bool = false) -> NSMenuItem {
            let entry = parent.addItem(withTitle: title, action: action, keyEquivalent: "")
            entry.target = self
            entry.state = checked ? .on : .off
            return entry
        }

        add(tr("Settings…", "设置…"), #selector(openSettings), to: menu).keyEquivalent = ","
        menu.addItem(.separator())
        add(tr("Refresh Now", "立即刷新"), #selector(refreshQuotes), to: menu).isEnabled =
            !store.fetching && !store.choices.menu.isEmpty
        let intervals = NSMenu()
        menu.addItem(withTitle: tr("Refresh interval", "刷新间隔"), action: nil, keyEquivalent: "").submenu = intervals
        for seconds in Choices.intervals {
            add(Choices.intervalLabel(seconds), #selector(changeInterval(_:)), to: intervals,
                checked: store.choices.seconds == seconds).tag = seconds
        }
        let display = NSMenu()
        menu.addItem(withTitle: tr("Menu Bar Display", "菜单栏显示"), action: nil, keyEquivalent: "").submenu = display
        for style in SymbolStyle.allCases {
            add(style.title, #selector(changeStyle(_:)), to: display,
                checked: store.appearance.style == style).representedObject = style.rawValue
        }
        display.addItem(.separator())
        add(tr("Bold", "加粗"), #selector(toggleBold), to: display, checked: store.appearance.bold)
        menu.addItem(.separator())
        add(tr("Quit Ticker", "退出 Ticker"), #selector(quitTicker), to: menu).keyEquivalent = "q"
        return menu
    }

    @objc private func refreshQuotes() { store.refresh() }
    @objc private func changeInterval(_ sender: NSMenuItem) { store.choices.seconds = sender.tag }
    @objc private func changeStyle(_ sender: NSMenuItem) {
        if let raw = sender.representedObject as? String, let style = SymbolStyle(rawValue: raw) {
            store.appearance.style = style
        }
    }
    @objc private func toggleBold() { store.appearance.bold.toggle() }
    @objc private func quitTicker() { NSApp.terminate(nil) }

    private func statusScreen(for button: NSStatusBarButton) -> NSScreen? {
        let pointer = NSEvent.mouseLocation
        if let screen = button.window?.screen, MenuBarHit.contains(pointer, in: screen.frame) {
            return screen
        }
        return NSScreen.screens.first { MenuBarHit.contains(pointer, in: $0.frame) }
            ?? button.window?.screen ?? NSScreen.main
    }

    // Status bar clicks may be relayed by a separate menu bar window.
    // Only the button action may toggle the panel for these events.
    private func hitsStatusButton(_ event: NSEvent) -> Bool {
        guard let button = item.button, let bar = button.window else { return false }
        if event.window === bar { return true }
        let frame = bar.convertToScreen(button.convert(button.bounds, to: nil))
        let point = event.window?.convertPoint(toScreen: event.locationInWindow) ?? event.locationInWindow
        let screen = bar.screen
        let target = MenuBarHit.buttonFrame(frame, window: bar.frame,
            screenTop: screen?.frame.maxY ?? frame.maxY,
            visibleTop: screen?.visibleFrame.maxY ?? frame.maxY)
        return MenuBarHit.contains(point, in: target)
            || MenuBarHit.contains(NSEvent.mouseLocation, in: target)
    }

    private func dismissForOutsideClick(_ event: NSEvent) {
        guard popover.isShown else { return }
        if event.type == .leftMouseDown, !primaryClicks.claim(event.timestamp) { return }
        popover.performClose(nil)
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
        globalMonitor = NSEvent.addGlobalMonitorForEvents(matching: mouse) { [weak self] event in
            guard let self, !self.hitsStatusButton(event) else { return }
            self.dismissForOutsideClick(event)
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
            if self.hitsStatusButton(event) { return event }
            let target = event.window
            let panel = self.popover.contentViewController?.view.window
            // Sort and context menus may have their own AppKit windows.
            if let target, target === panel || target.parent === panel ||
                target.level.rawValue >= NSWindow.Level.popUpMenu.rawValue { return event }
            self.dismissForOutsideClick(event)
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

enum MenuBarHit {
    // The status button can be inset on both sides vertically. Use the full
    // menu bar strip, keeping the button's horizontal span. With auto-hide,
    // visibleFrame may reserve no space, so use the status window instead.
    static func buttonFrame(_ button: CGRect, window: CGRect,
                            screenTop: CGFloat, visibleTop: CGFloat) -> CGRect {
        let bottom = visibleTop < screenTop ? visibleTop : min(window.minY, button.minY)
        return CGRect(x: button.minX, y: bottom, width: button.width, height: screenTop - bottom)
    }

    // CGRect.contains excludes the top edge in AppKit screen coordinates.
    static func contains(_ point: CGPoint, in frame: CGRect) -> Bool {
        !frame.isEmpty && point.x >= frame.minX && point.x < frame.maxX
            && point.y >= frame.minY && point.y <= frame.maxY
    }
}

enum PanelPlacement {
    static let rowHeight: CGFloat = 26

    static func listHeight(count: Int, screenHeight: CGFloat) -> CGFloat {
        let rows = max(1, Int((screenHeight / 2 / rowHeight).rounded()))
        return CGFloat(min(count, rows)) * rowHeight
    }

    static func origin(frame: CGRect, anchor: CGRect, visible: CGRect) -> CGPoint {
        let top = min(anchor.minY, visible.maxY)
        let x = max(visible.minX, min(frame.minX, visible.maxX - frame.width))
        let y = min(top - frame.height, max(visible.minY, frame.minY))
        return CGPoint(x: x, y: y)
    }
}

// A menu-bar press may reach an outside-click monitor and the button action
// in either order. Only one of them should change the popover for that press.
struct PrimaryClickTracker {
    private var lastTimestamp: TimeInterval?

    mutating func claim(_ timestamp: TimeInterval) -> Bool {
        if let lastTimestamp, timestamp <= lastTimestamp { return false }
        lastTimestamp = timestamp
        return true
    }
}

enum StatusClick {
    case open, close, shortcuts

    static func action(secondary: Bool, shown: Bool) -> Self {
        if secondary { return .shortcuts }
        return shown ? .close : .open
    }
}
