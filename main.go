package main

import (
	"fmt"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"log"
	"slices"
	"strings"
)

func main() {
	a := newApp()
	mygo.App.SetName("Ticker")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(a.ready)
	if e := mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}
func (a *app) ready() {
	a.start()
	a.mount()
	mygo.Updater.ConfirmStart()
	a.scheduleUpdates()
	if a.first {
		a.open()
	}
}
func (a *app) mount() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{ID: bundle, Title: "Ticker"})
	if err != nil {
		log.Fatal(err)
	}
	a.win = mygo.NewWindow(mygo.WindowOptions{Title: "Ticker", Hidden: true, Frameless: true, Width: 474, Height: 240, DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true, AlwaysOnTop: true, SkipTaskbar: true, Content: ui.View(a.panel)})
	hideOnClose(a.win)
	a.win.OnBlur(func() {
		r, d := a.panelAnchor, a.panelDisplay
		if !inBar(mygo.Screen.CursorScreenPoint(), r, d) {
			a.win.Hide()
		}
	})
	a.tray.OnClick(func() {
		if a.win.IsVisible() {
			a.win.Hide()
			return
		}
		a.panelAnchor, a.panelDisplay = a.anchor()
		if a.panelAnchor.Height <= 0 || a.panelAnchor.Width <= 0 {
			p := mygo.Screen.CursorScreenPoint()
			a.panelDisplay = mygo.Screen.DisplayNearestPoint(p)
			a.panelAnchor = fallbackAnchor(p, a.panelDisplay, a.panelAnchor.Width)
		}
		a.position()
		a.win.Show()
		a.win.Focus()
	})
	a.tray.OnRightClick(a.quick)
	mygo.App.OnLocaleChanged(func(locale string) {
		a.system = locale
		if a.cfg.Language == "system" {
			a.lang.Set(locale)
			a.paint()
			a.filter()
		}
	})
	a.paint()
}
func hideOnClose(w *mygo.Window) {
	w.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			w.Hide()
		}
	})
}
func (a *app) anchor() (mygo.Rectangle, mygo.Display) {
	r := a.tray.Bounds()
	return r, mygo.Screen.DisplayNearestPoint(mygo.Point{X: r.X + r.Width/2, Y: r.Y + r.Height/2})
}

// AppKit delivers presses over the whole menu strip, including both edges.
func inBar(p mygo.Point, r mygo.Rectangle, d mygo.Display) bool {
	return p.X >= r.X && p.X < r.X+r.Width && p.Y >= min(d.Bounds.Y, r.Y) && p.Y <= max(d.WorkArea.Y, r.Y+r.Height)
}
func panelRect(r, area mygo.Rectangle, n int) mygo.Rectangle {
	w := min(474, area.Width)
	h := min(area.Height, 132+min(max(1, n), max(1, area.Height/56))*28)
	x := max(area.X, min(r.X+(r.Width-w)/2, area.X+area.Width-w))
	y := min(area.Y+area.Height-h, max(area.Y, r.Y+r.Height)+4)
	return mygo.Rectangle{X: x, Y: y, Width: w, Height: h}
}
func (a *app) position() {
	r, d := a.panelAnchor, a.panelDisplay
	a.win.SetBounds(panelRect(r, d.WorkArea, len(a.cfg.Menu)))
}
func (a *app) open() {
	a.win.Hide()
	if a.prefs == nil {
		a.prefs = mygo.NewWindow(mygo.WindowOptions{Title: "Ticker", Width: 740, Height: 680, MinWidth: 680, MinHeight: 520, Hidden: true, Content: ui.View(a.preferences)})
		hideOnClose(a.prefs)
		a.prefs.OnBlur(func() { a.reveal = 0; a.removing = 0; bump(a.settings) })
	}
	a.filter()
	a.prefs.Show()
	a.prefs.Focus()
}
func (a *app) title() string {
	var parts []string
	for _, x := range a.items() {
		if slices.Contains(a.cfg.Bar, x.ID) && (x.kind() != "crypto" || len(a.keys.keys) > 0) {
			parts = append(parts, x.barLabel(a.zh(), a.cfg.Appearance.Style)+" "+x.price(a.prices[x.ID].Value, true))
		}
	}
	if len(parts) == 0 {
		return "Ticker"
	}
	if a.warning() != "" {
		parts[0] = "⚠︎ " + parts[0]
	}
	return strings.Join(parts, "   ")
}
func (a *app) paint() {
	bump(a.rev)
	if a.tray == nil {
		return
	}
	a.tray.SetTitle(a.title())
	a.tray.SetToolTip("Ticker  ·  " + a.last)
	statusFont(a.cfg.Appearance)
	if a.win.IsVisible() {
		a.position()
	}
}

// MyGo exposes the status title but not its point size or weight. Limit the
// AppKit adjustment to this process's own status button.
func statusFont(style appearance) objc.ID {
	var button objc.ID
	sel := objc.RegisterName
	windows := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication")).Send(sel("windows"))
	var visit func(objc.ID) bool
	visit = func(view objc.ID) bool {
		if view == 0 {
			return false
		}
		if view.Send(sel("isKindOfClass:"), objc.GetClass("NSStatusBarButton")) != 0 {
			weight := 0.0
			if style.Bold {
				weight = 0.4
			}
			font := objc.ID(objc.GetClass("NSFont")).Send(sel("monospacedDigitSystemFontOfSize:weight:"), float64(style.Size), weight)
			button = view
			view.Send(sel("setFont:"), font)
			return true
		}
		children := view.Send(sel("subviews"))
		for i, n := uintptr(0), uintptr(children.Send(sel("count"))); i < n; i++ {
			if visit(children.Send(sel("objectAtIndex:"), i)) {
				return true
			}
		}
		return false
	}
	for i, n := uintptr(0), uintptr(windows.Send(sel("count"))); i < n; i++ {
		if visit(windows.Send(sel("objectAtIndex:"), i).Send(sel("contentView"))) {
			break
		}
	}
	return button
}
func (a *app) interval(v int) string {
	if v < 60 {
		return a.t("30 sec", "30 秒")
	}
	return fmt.Sprint(v/60) + a.t(" min", " 分钟")
}
func (a *app) setInterval(v int) { a.cfg.Seconds = v; a.schedule(); a.persist() }
func (a *app) style(k string) string {
	return map[string]string{"short": a.t("Short  ₿ Ξ S", "简写  ₿ Ξ S"), "initial": a.t("Initial  B E S", "首字母  B E S"), "ticker": a.t("Full  BTC ETH", "完整  BTC ETH")}[k]
}

var styles = []string{"short", "initial", "ticker"}

func (a *app) quick() {
	a.win.Hide()
	item := func(s string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: s, Click: func(*mygo.MenuItem, *mygo.Window) { fn() }}
	}
	check := func(s string, b bool, fn func()) *mygo.MenuItem {
		if b {
			s = "✓  " + s
		}
		return item(s, fn)
	}
	var times, look []*mygo.MenuItem
	for _, v := range intervals {
		times = append(times, check(a.interval(v), a.cfg.Seconds == v, func() { a.setInterval(v) }))
	}
	ap := &a.cfg.Appearance
	for _, k := range styles {
		look = append(look, check(a.style(k), ap.Style == k, func() { ap.Style = k; a.persist() }))
	}
	look = append(look, check(a.t("Bold", "加粗"), ap.Bold, func() { ap.Bold = !ap.Bold; a.persist() }))
	for i := 10; i <= 14; i++ {
		look = append(look, check(fmt.Sprintf("%d pt", i), ap.Size == i, func() { ap.Size = i; a.persist() }))
	}
	a.tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{item(a.t("Settings…", "设置…"), a.open), item(a.t("Refresh", "刷新"), a.refresh), {Label: a.t("Interval", "刷新间隔"), Submenu: times}, {Label: a.t("Appearance", "外观"), Submenu: look}, mygo.Separator(), item(a.t("Quit Ticker", "退出 Ticker"), mygo.App.Quit)}))
	defer a.tray.SetMenu(nil)
	a.tray.PopUpMenu()
}

func fallbackAnchor(p mygo.Point, d mygo.Display, width int) mygo.Rectangle {
	width = max(width, 32)
	return mygo.Rectangle{X: p.X - width/2, Y: d.Bounds.Y, Width: width, Height: max(24, d.WorkArea.Y-d.Bounds.Y)}
}
