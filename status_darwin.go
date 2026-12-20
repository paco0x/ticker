package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

func setupPlatform()             { mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory) }
func (a *app) setupStatus()      {}
func (a *app) platformSettings() {}
func (a *app) paintStatus() {
	a.tray.SetTitle(a.title())
	a.tray.SetToolTip("Ticker  ·  " + a.refreshStatus() + a.warningTip())
	statusFont(a.cfg.Appearance)
}
func (a *app) barName() string             { return a.t("Menu bar", "菜单栏") }
func (a *app) vaultName() string           { return a.t("Keychain", "钥匙串") }
func (a *app) hitStatus(p mygo.Point) bool { return inBar(p, a.panelAnchor, a.panelDisplay) }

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

// AppKit delivers presses over the whole menu strip, including both edges.
func inBar(p mygo.Point, r mygo.Rectangle, d mygo.Display) bool {
	return p.X >= r.X && p.X < r.X+r.Width && p.Y >= min(d.Bounds.Y, r.Y) && p.Y <= max(d.WorkArea.Y, r.Y+r.Height)
}
func panelRect(r, area mygo.Rectangle, n, width int) mygo.Rectangle {
	w := min(width, area.Width)
	h := min(area.Height, 132+min(max(1, n), max(1, area.Height/56))*28)
	x := max(area.X, min(r.X+(r.Width-w)/2, area.X+area.Width-w))
	y := min(area.Y+area.Height-h, max(area.Y, r.Y+r.Height)+4)
	return mygo.Rectangle{X: x, Y: y, Width: w, Height: h}
}
func (a *app) position() {
	r, d := a.panelAnchor, a.panelDisplay
	a.win.SetBounds(panelRect(r, d.WorkArea, a.panelRows(), a.panelWidth()))
}
func fallbackAnchor(p mygo.Point, d mygo.Display, width int) mygo.Rectangle {
	width = max(width, 32)
	return mygo.Rectangle{X: p.X - width/2, Y: d.Bounds.Y, Width: width, Height: max(24, d.WorkArea.Y-d.Bounds.Y)}
}

type platformState struct{}

func (a *app) loginHint() string {
	return a.t("Check System Settings → General → Login Items", "请检查系统设置 → 通用 → 登录项")
}
