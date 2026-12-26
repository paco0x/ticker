package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestWindowsStrip(t *testing.T) {
	a := sample()
	parts := []string{"₿ 46,393", "Ξ 1,544", "Xiaomi HK$24.22", "USD/CNY 6.7049", "TSLA $334.15"}
	g := grid(parts, "double", 11, 0)
	if g.columns != 2 || g.rows != 2 || len(g.cells) != 4 || grid(parts, "double", 11, 1).cells[0] != parts[4] || grid(parts, "double", 11, 2).cells[0] != parts[0] {
		t.Fatal(g)
	}
	if grid(parts, "off", 11, 0).columns != 0 || grid(parts, "line", 11, 0).rows != 1 || grid(parts, "single", 11, 0).columns != 1 {
		t.Fatal()
	}
	clicked := false
	u := ui.NewTester(func() { a.drawGridOn(g, func() { clicked = true }, true) }, float32(g.width), float32(g.height))
	defer u.Close()
	shot(u, "windows")
	if err := u.Click("46,393"); err != nil || !clicked || !u.HasText("6.7049") {
		t.Fatal(err, u.Texts())
	}
}
func TestCompactQuotes(t *testing.T) {
	a := sample()
	g := grid([]string{"BTC 49,341", "ETH 1,571"}, "double", a.cfg.Appearance.Size, 0)
	clicked := false
	u := ui.NewTester(func() { a.drawGridOn(g, func() { clicked = true }, false) }, float32(g.width), float32(g.height))
	defer u.Close()
	if err := u.Click("BTC 49,341   ETH 1,571"); err != nil || !clicked {
		t.Fatal(err, u.Texts())
	}
}

func TestTaskbarGeometry(t *testing.T) {
	area := mygo.Rectangle{Width: 1920, Height: 1032}
	bar := mygo.Rectangle{Y: 1032, Width: 1920, Height: 48}
	tray := mygo.Rectangle{X: 1680, Y: 1032, Width: 240, Height: 48}
	g := grid([]string{"BTC 46,393", "ETH 1,544"}, "double", 11, 0)
	r, ok := stripRect(g, bar, tray)
	if !ok || r.X+r.Width > tray.X || r.Y < bar.Y || r.Y+r.Height > 1080 {
		t.Fatal(r)
	}
	for _, invalid := range []mygo.Rectangle{{}, {Y: 1032, Width: 1920, Height: 48}, {X: 1680, Width: 240, Height: 48}} {
		if _, ok := stripRect(g, bar, invalid); ok {
			t.Fatal("unexpected slot", invalid)
		}
	}
	g.height = bar.Height + 1
	if _, ok := stripRect(g, bar, tray); ok {
		t.Fatal("strip exceeds taskbar height")
	}
	area.X = -1920
	for _, width := range []int{panelWidth, 540, area.Width + 1} {
		for _, y := range []int{0, 1040} {
			p := flyoutRect(mygo.Rectangle{X: -55, Y: y, Width: 20, Height: 20}, area, 900, width)
			if p.Width != min(width, area.Width) || p.X < area.X || p.X+p.Width > 0 || p.Y < 0 || p.Y+p.Height > area.Height {
				t.Fatal(p)
			}
		}
	}
}

func TestFreeStripSlot(t *testing.T) {
	bar := mygo.Rectangle{Width: 2560, Y: 1392, Height: 48}
	tray := mygo.Rectangle{X: 2146, Y: 1392, Width: 414, Height: 48}
	r := mygo.Rectangle{X: 1923, Y: 1406, Width: 218, Height: 20}
	monitor := mygo.Rectangle{X: 1903, Y: 1400, Width: 245, Height: 32}
	tasks := mygo.Rectangle{X: 992, Y: 1392, Width: 400, Height: 48}
	got, ok := freeStripSlot(r, bar, tray, []mygo.Rectangle{tasks, monitor})
	if !ok || got.X != 1680 || got.Y != r.Y {
		t.Fatal(got, ok)
	}
	if got, ok := freeStripSlot(r, bar, tray, []mygo.Rectangle{tasks}); !ok || got != r {
		t.Fatal(got, ok)
	}
	tasks.X, tasks.Width = 0, 1800
	if _, ok := freeStripSlot(r, bar, tray, []mygo.Rectangle{tasks, monitor}); ok {
		t.Fatal("no room between task buttons and monitor")
	}
	tray.X, monitor.X, r.X = 0, 414, 419
	if got, ok := freeStripSlot(r, bar, tray, []mygo.Rectangle{monitor}); !ok || got.X != 664 {
		t.Fatal(got, ok)
	}
}
