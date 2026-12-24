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
	u := ui.NewTester(func() { a.drawGrid(g, func() { clicked = true }) }, float32(g.width), float32(g.height))
	defer u.Close()
	shot(u, "windows")
	if err := u.Click("46,393"); err != nil || !clicked || !u.HasText("6.7049") {
		t.Fatal(err, u.Texts())
	}
}
func TestTaskbarGeometry(t *testing.T) {
	area := mygo.Rectangle{Width: 1920, Height: 1032}
	bar := mygo.Rectangle{Y: 1032, Width: 1920, Height: 48}
	tray := mygo.Rectangle{X: 1680, Y: 1032, Width: 240, Height: 48}
	g := grid([]string{"BTC 46,393", "ETH 1,544"}, "double", 11, 0)
	r := stripRect(g, area, bar, tray, false)
	if r.X+r.Width > tray.X || r.Y < bar.Y || r.Y+r.Height > 1080 {
		t.Fatal(r)
	}
	for _, outside := range []bool{true, false} {
		s := stripRect(g, area, bar, mygo.Rectangle{}, outside)
		if s.Y+s.Height > area.Height {
			t.Fatal(s)
		}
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
