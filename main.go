package main

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"log"
	"slices"
	"strings"
)

func main() {
	a := newApp()
	mygo.App.SetName("Ticker")
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if a.win != nil {
			a.open()
		}
	})
	setupPlatform()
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
	a.win = mygo.NewWindow(mygo.WindowOptions{Title: "Ticker", Hidden: true, Frameless: true, Width: a.panelWidth(), Height: 240, DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true, AlwaysOnTop: true, SkipTaskbar: true, Content: ui.View(a.panel)})
	hideOnClose(a.win)
	a.win.OnBlur(func() {
		if !a.hitStatus(mygo.Screen.CursorScreenPoint()) {
			a.win.Hide()
		}
	})
	a.tray.SetAccessibilityLabel("Ticker")
	a.setupStatus()
	a.tray.OnClick(func() { a.togglePanel(a.tray.Bounds()) })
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
func (a *app) open() {
	a.win.Hide()
	if a.prefs == nil {
		a.prefs = mygo.NewWindow(mygo.WindowOptions{Title: "Ticker", Width: 740, Height: 680, MinWidth: 680, MinHeight: 520, Hidden: true, Content: ui.View(a.preferences)})
		hideOnClose(a.prefs)
		a.prefs.OnFocus(func() {
			if enabled := mygo.App.OpenAtLogin(); enabled != a.login {
				a.login, a.loginError = enabled, ""
				bump(a.settings)
			}
		})
		a.prefs.OnBlur(func() { a.reveal = 0; a.removing = 0; bump(a.settings) })
	}
	a.filter()
	a.prefs.Show()
	a.prefs.Focus()
}
func (a *app) pinned() []string {
	var parts []string
	for _, x := range a.items() {
		if slices.Contains(a.cfg.Bar, x.ID) && (x.kind() != "crypto" || len(a.keys.keys) > 0) {
			parts = append(parts, x.barLabel(a.zh(), a.cfg.Appearance.Style)+" "+x.price(a.prices[x.ID].Value, true))
		}
	}
	return parts
}
func (a *app) title() string {
	parts := a.pinned()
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
	a.paintStatus()
	if a.win.IsVisible() {
		a.position()
	}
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

func (a *app) togglePanel(r mygo.Rectangle) {
	if a.win.IsVisible() {
		a.win.Hide()
		return
	}
	d := mygo.Screen.DisplayNearestPoint(mygo.Point{X: r.X + r.Width/2, Y: r.Y + r.Height/2})
	if r.Height <= 0 || r.Width <= 0 {
		p := mygo.Screen.CursorScreenPoint()
		d = mygo.Screen.DisplayNearestPoint(p)
		r = fallbackAnchor(p, d, r.Width)
	}
	a.panelAnchor, a.panelDisplay = r, d
	if a.editing || a.detailError != "" {
		a.editing = false
		a.detailError = ""
		bump(a.rev)
	}
	a.position()
	a.win.Show()
	a.win.Focus()
}
