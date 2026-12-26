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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/sys/windows"
)

//go:embed Assets/Ticker.png
var trayIcon []byte

type platformState struct {
	strip        *mygo.Window
	stripInside  bool
	clock        *clockHost
	clockVisible bool
	pricesGrid   priceGrid
	page, ticks  int
	stripRev     *ui.Signal[int]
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
	a.tray.OnAppearanceChange(func() { bump(a.stripRev) })
	// MyGo enforces DisableMove on WM_WINDOWPOSCHANGING, even for SetBounds.
	// Keep the strip movable so Explorer's tray can be followed.
	a.strip = mygo.NewWindow(mygo.WindowOptions{Title: "Ticker", Hidden: true, Frameless: true, Transparent: true, DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true, DisableFocus: true, DisableShadow: true, SkipTaskbar: true, AlwaysOnTop: true, Width: 180, Height: 36, Content: ui.View(func() {
		ui.Current().Root().Style(s.Background(s.Transparent))
		ui.Dynamic(func() {
			a.stripRev.Get()
			g := a.pricesGrid
			if a.clockVisible {
				g = priceGrid{}
			}
			a.drawGridOn(g, func() { a.togglePanel(a.strip.Bounds()) }, a.stripInside, a.tray.Dark())
		})
	})})
	hideOnClose(a.strip)
	a.clock = openClock(a.strip.NativeHandle())
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.clock.close() })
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
	user32         = windows.NewLazySystemDLL("user32.dll")
	findWindow     = user32.NewProc("FindWindowExW")
	getRect        = user32.NewProc("GetWindowRect")
	foreground     = user32.NewProc("GetForegroundWindow")
	setParent      = user32.NewProc("SetParent")
	getAncestor    = user32.NewProc("GetAncestor")
	getStyle       = user32.NewProc("GetWindowLongW")
	setStyle       = user32.NewProc("SetWindowLongW")
	screenToClient = user32.NewProc("ScreenToClient")
	setPos         = user32.NewProc("SetWindowPos")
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

// Only change Ticker's HWND. Explorer owns the taskbar and all its layout.
func attachStrip(hwnd, parent uintptr) bool {
	const styleIndex = ^uintptr(15) // GWL_STYLE
	const child, popup = 0x40000000, 0x80000000
	old, _, _ := getStyle.Call(hwnd, styleIndex)
	if parent != 0 {
		setStyle.Call(hwnd, styleIndex, old&^popup|child)
	}
	setParent.Call(hwnd, parent)
	actual, _, _ := getAncestor.Call(hwnd, 1) // GA_PARENT
	if parent != 0 && actual != parent {
		setStyle.Call(hwnd, styleIndex, old)
		return false
	}
	if parent == 0 {
		setStyle.Call(hwnd, styleIndex, old&^child|popup)
	}
	return true
}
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
	hwnd := a.strip.NativeHandle()
	r := stripRect(g, d.WorkArea, bar, notify, a.cfg.AboveTaskbar)
	inside := notify.Width > 0 && !a.cfg.AboveTaskbar && r.Y >= bar.Y && r.Y+r.Height <= bar.Y+bar.Height
	if inside {
		tasks := shellWindow(shell, "ReBarWindow32")
		var owner uint32
		windows.GetWindowThreadProcessId(windows.HWND(shell), &owner)
		var occupied []mygo.Rectangle
		for child := uintptr(0); ; {
			child, _, _ = findWindow.Call(shell, child, 0, 0)
			if child == 0 {
				break
			}
			var pid uint32
			h := windows.HWND(child)
			if child != hwnd && windows.IsWindowVisible(h) {
				windows.GetWindowThreadProcessId(h, &pid)
				if child == tasks || pid != 0 && pid != owner {
					occupied = append(occupied, windowRect(child, scale))
				}
			}
		}
		r, inside = freeStripSlot(r, bar, notify, occupied)
	}
	parent, _, _ := getAncestor.Call(hwnd, 1)
	if inside && parent != shell {
		inside = attachStrip(hwnd, shell)
	}
	if !inside {
		if a.stripInside {
			attachStrip(hwnd, 0)
		}
		r = stripRect(g, d.WorkArea, bar, notify, true)
	}
	changed := inside != a.stripInside
	if changed {
		a.stripInside = inside
		bump(a.stripRev)
	}
	if inside {
		// Child coordinates are relative to the taskbar client origin.
		if changed || r != windowRect(hwnd, scale) {
			pixel := func(n int) int32 { return int32(math.Round(float64(n) * scale)) }
			pt := struct{ X, Y int32 }{X: pixel(r.X), Y: pixel(r.Y)}
			screenToClient.Call(shell, uintptr(unsafe.Pointer(&pt)))
			setPos.Call(hwnd, 0, uintptr(pt.X), uintptr(pt.Y), uintptr(pixel(r.Width)), uintptr(pixel(r.Height)), 0x30)
		}
	} else if changed || r != a.strip.Bounds() {
		a.strip.SetBounds(r)
	}
	var markup string
	if inside && a.clock != nil {
		markup = clockMarkup(g, a.cfg.Appearance, a.tray.Dark())
	}
	actual := windowRect(hwnd, 1)
	if visible := a.clock.update(markup, actual.Width, actual.Height); visible != a.clockVisible {
		a.clockVisible = visible
		bump(a.stripRev)
	}
	if !a.strip.IsVisible() {
		a.strip.ShowInactive()
	}
	if !inside && !a.win.IsVisible() && !a.strip.IsFocused() {
		// HWND_TOPMOST, SWP_NOSIZE | SWP_NOMOVE | SWP_NOACTIVATE.
		setPos.Call(a.strip.NativeHandle(), ^uintptr(0), 0, 0, 0, 0, 0x13)
	}
}

func (a *app) loginHint() string {
	return a.t("Check Settings → Apps → Startup", "请检查设置 → 应用 → 启动")
}
