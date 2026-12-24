package main

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"log"
	"runtime"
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
func (a *app) setTranslucentPanel(on bool) {
	a.cfg.TranslucentPanel = on
	if a.win != nil {
		a.win.SetActiveAppearance(on)
		if on {
			a.win.SetVibrancy(mygo.VibrancyGlassClear)
		} else {
			a.win.SetVibrancy(mygo.VibrancyNone)
		}
	}
	a.persist()
}

func (a *app) mount() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{ID: bundle, Title: "Ticker"})
	if err != nil {
		log.Fatal(err)
	}
	// Windows needs a material at creation to support enabling it later.
	material := mygo.VibrancyNone
	if a.cfg.TranslucentPanel || runtime.GOOS == "windows" {
		material = mygo.VibrancyGlassClear
	}
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "Ticker", Hidden: true, Frameless: true, Width: a.panelWidth(), Height: 240,
		DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true,
		AlwaysOnTop: true, SkipTaskbar: true, CornerRadius: 16,
		Transparent: runtime.GOOS == "darwin", Vibrancy: material, Content: ui.View(a.panel),
	})
	if !a.cfg.TranslucentPanel && material != mygo.VibrancyNone {
		a.win.SetVibrancy(mygo.VibrancyNone)
	}
	// A floating panel otherwise frosts clear glass when another app is active.
	if a.cfg.TranslucentPanel {
		a.win.SetActiveAppearance(true)
	}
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

func (a *app) quickItems() []*mygo.MenuItem {
	item := func(s string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: s, Click: func(*mygo.MenuItem, *mygo.Window) { fn() }}
	}
	ap := &a.cfg.Appearance
	bold := &mygo.MenuItem{Label: a.t("Bold", "加粗"), Type: mygo.MenuItemCheckbox, Checked: ap.Bold, Click: func(it *mygo.MenuItem, _ *mygo.Window) { ap.Bold = it.Checked; a.persist() }}
	size := &mygo.MenuItem{Label: fmt.Sprintf(a.t("Font size · %d pt", "字号 · %d pt"), ap.Size)}
	for i := 10; i <= 14; i++ {
		option := item(fmt.Sprintf("%d pt", i), func() { ap.Size = i; a.persist() })
		option.Type, option.Checked = mygo.MenuItemRadio, i == ap.Size
		size.Submenu = append(size.Submenu, option)
	}
	return []*mygo.MenuItem{
		item(a.t("Refresh now", "立即刷新"), a.refresh),
		mygo.Separator(),
		bold, size,
		item(a.t("Settings…", "设置…"), func() { a.preferenceTab.Set(watchlistTab); a.open() }),
		mygo.Separator(),
		item(a.t("Quit Ticker", "退出 Ticker"), mygo.App.Quit),
	}
}

func (a *app) quick() {
	a.win.Hide()
	a.tray.SetMenu(mygo.NewMenu(a.quickItems()))
	defer a.tray.SetMenu(nil)
	a.tray.PopUpMenu()
}

func (a *app) togglePanel(r mygo.Rectangle) {
	if a.win.IsVisible() {
		a.win.Hide()
		return
	}
	a.preparePanel(r)
	a.win.Show()
	a.win.Focus()
}

func (a *app) preparePanel(r mygo.Rectangle) {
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
}

// Preview without moving keyboard focus away from the slider.
func (a *app) previewPanel() bool {
	if a.win == nil || a.prefs == nil || a.win.IsVisible() {
		return false
	}
	a.preparePanel(a.tray.Bounds())
	r, p := a.win.Bounds(), a.prefs.Bounds()
	area := a.panelDisplay.WorkArea
	if r.X < p.X+p.Width && r.X+r.Width > p.X {
		if p.X-r.Width-8 >= area.X {
			r.X = p.X - r.Width - 8
		} else if p.X+p.Width+8+r.Width <= area.X+area.Width {
			r.X = p.X + p.Width + 8
		} else {
			r.X = area.X
		}
		a.win.SetBounds(r)
	}
	a.win.ShowInactive()
	return true
}
