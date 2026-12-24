package main

import (
	_ "embed"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"golang.org/x/sys/windows"
)

//go:embed Assets/Ticker.png
var trayIcon []byte

type platformState struct {
	strip       *mygo.Window
	pricesGrid  priceGrid
	page, ticks int
	stripRev    *ui.Signal[int]
}

func setupPlatform()               {}
func swiftConfig() (config, error) { return config{}, errors.New("no previous settings") }
func (a *app) barName() string     { return a.t("Taskbar", "任务栏") }
func (a *app) vaultName() string   { return a.t("Credential Manager", "凭据管理器") }
func fallbackAnchor(p mygo.Point, _ mygo.Display, _ int) mygo.Rectangle {
	return mygo.Rectangle{X: p.X - 8, Y: p.Y - 8, Width: 16, Height: 16}
}
func (a *app) hitStatus(p mygo.Point) bool {
	inside := func(r mygo.Rectangle) bool {
		return p.X >= r.X && p.X < r.X+r.Width && p.Y >= r.Y && p.Y < r.Y+r.Height
	}
	return inside(a.tray.Bounds()) || a.strip.IsVisible() && inside(a.strip.Bounds())
}
func (a *app) position() {
	a.win.SetBounds(flyoutRect(a.panelAnchor, a.panelDisplay.WorkArea, a.panelHeight(), a.panelWidth()))
}
func (a *app) setupStatus() {
	a.tray.SetIcon(trayIcon, false)
	a.stripRev = ui.NewSignal(0)
	a.strip = mygo.NewWindow(mygo.WindowOptions{Title: "Ticker", Hidden: true, Frameless: true, DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true, DisableMove: true, DisableFocus: true, DisableShadow: true, SkipTaskbar: true, AlwaysOnTop: true, Width: 180, Height: 36, Content: ui.View(func() {
		ui.Dynamic(func() { a.stripRev.Get(); a.drawGrid(a.pricesGrid, func() { a.togglePanel(a.strip.Bounds()) }) })
	})})
	hideOnClose(a.strip)
	// Explorer can restart or move the notification area independently of prices.
	var tick func()
	tick = func() {
		time.AfterFunc(time.Second, func() {
			mygo.RunOnMain(func() {
				if a.pricesGrid.columns > 0 {
					a.ticks++
					if a.ticks%6 == 0 {
						a.page++
						a.showPage()
					}
					a.placeStrip()
				}
				tick()
			})
		})
	}
	tick()
}
func (a *app) paintStatus() {
	tip := strings.Join(a.pinned(), "   ")
	if tip == "" {
		tip = "Ticker"
	}
	// The Windows tray tooltip holds only 127 UTF-16 units.
	if issues := a.warnings(); len(issues) > 0 {
		tip = "⚠ " + issues[0]
		if len(issues) > 1 {
			tip = fmt.Sprintf("⚠ %d %s · %s", len(issues), a.t("warnings", "条提醒"), issues[0])
		}
	} else {
		tip += "  ·  " + a.refreshStatus()
	}
	a.tray.SetToolTip(tip)
	a.page = 0
	a.ticks = 0
	a.showPage()
	a.placeStrip()
}
func (a *app) showPage() {
	g := grid(a.pinned(), a.cfg.TrayLayout, a.cfg.Appearance.Size, a.page)
	prev := a.pricesGrid
	a.pricesGrid = g
	if prev.width != g.width || prev.rows != g.rows || prev.columns != g.columns || !slices.Equal(prev.cells, g.cells) || a.page == 0 {
		bump(a.stripRev)
	}
}
func (a *app) platformSettings() {
	ui.Row().Style(line).Children(func() {
		ui.Text(a.t("Price layout", "价格布局")).Style(strong)
		choice(a.cfg.TrayLayout, []string{"double", "single", "line", "off"}, func(k string) string {
			switch k {
			case "single":
				return a.t("One column", "单栏")
			case "line":
				return a.t("One row", "单行")
			case "off":
				return a.t("Tray icon only", "仅托盘图标")
			default:
				return a.t("Two columns", "双栏")
			}
		}, func(k string) { a.cfg.TrayLayout = k; a.persist() })
		check(a.cfg.AboveTaskbar, a.t("Outside taskbar", "放在任务栏外侧"), func(b bool) { a.cfg.AboveTaskbar = b; a.persist() })
	})
}

var (
	user32     = windows.NewLazySystemDLL("user32.dll")
	findWindow = user32.NewProc("FindWindowExW")
	getRect    = user32.NewProc("GetWindowRect")
	foreground = user32.NewProc("GetForegroundWindow")
	topmost    = user32.NewProc("SetWindowPos")
)

func shellWindow(parent uintptr, class string) uintptr {
	name, _ := windows.UTF16PtrFromString(class)
	h, _, _ := findWindow.Call(parent, 0, uintptr(unsafe.Pointer(name)), 0)
	return h
}
func windowRect(hwnd uintptr, scale float64) mygo.Rectangle {
	var r struct{ L, T, R, B int32 }
	if hwnd == 0 {
		return mygo.Rectangle{}
	}
	ok, _, _ := getRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return mygo.Rectangle{}
	}
	dip := func(n int32) int { return int(math.Round(float64(n) / scale)) }
	return mygo.Rectangle{X: dip(r.L), Y: dip(r.T), Width: dip(r.R - r.L), Height: dip(r.B - r.T)}
}

// Read the primary shell's geometry only. Never resize or reparent Explorer.
func (a *app) placeStrip() {
	d := mygo.Screen.PrimaryDisplay()
	scale := max(1, d.ScaleFactor)
	shell := shellWindow(0, "Shell_TrayWnd")
	bar := windowRect(shell, scale)
	g := a.pricesGrid
	fg, _, _ := foreground.Call()
	frame := windowRect(fg, scale)
	full := fg != shell && fg != shellWindow(0, "Progman") && fg != shellWindow(0, "WorkerW") && frame == d.Bounds
	if g.columns == 0 || bar.Width == 0 || full || bar.Y >= d.Bounds.Height-2 || bar.X >= d.Bounds.Width-2 || bar.Y+bar.Height <= 2 || bar.X+bar.Width <= 2 {
		if a.strip.IsVisible() {
			a.strip.Hide()
		}
		return
	}
	notify := windowRect(shellWindow(shell, "TrayNotifyWnd"), scale)
	r := stripRect(g, d.WorkArea, bar, notify, a.cfg.AboveTaskbar)
	if r != a.strip.Bounds() {
		a.strip.SetBounds(r)
	}
	if !a.strip.IsVisible() {
		a.strip.ShowInactive()
	}
	if !a.win.IsVisible() && !a.strip.IsFocused() {
		// HWND_TOPMOST, SWP_NOSIZE | SWP_NOMOVE | SWP_NOACTIVATE.
		topmost.Call(a.strip.NativeHandle(), ^uintptr(0), 0, 0, 0, 0, 0x13)
	}
}

func (a *app) loginHint() string {
	return a.t("Check Settings → Apps → Startup", "请检查设置 → 应用 → 启动")
}
