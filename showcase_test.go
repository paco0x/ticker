package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"image/png"
	"math"
	"os"
	"testing"
)

// Render both README examples from the app views and synthetic quotes.
// No settings, user files, Keychain or network access.
func TestShowcase(t *testing.T) {
	if os.Getenv("TICKER_SHOWCASE") != "1" {
		t.Skip()
	}
	data, err := os.ReadFile("Assets/Ticker.png")
	if err != nil {
		t.Fatal(err)
	}
	icon, err := ui.DecodeBitmap(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "zh-Hans"} {
		a := sample()
		a.cfg.Language = lang
		a.cfg.Bar = []string{"bitcoin", "ethereum"}
		a.keys.keys = []account{{"Demo", "sample"}}
		a.last = "09:41"
		a.cfg.Appearance.Size = 13
		a.cfg.Appearance.Style = "ticker"
		g := grid(a.pinned(), "double", 13, 0)
		a.cfg.Appearance.Style = "short"
		view := func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), ui.GradientFill(ui.LinearGradient{From: s.Hex("#101739"), To: s.Hex("#622380"), Angle: 112})).Draw(func(p *ui.Painter, r ui.Rect) {
				for j := 0; j < 90; j++ {
					var path ui.Path
					for i := 0; i <= 240; i++ {
						x, y := float64(i)/240, float64(j)/90
						u := float32(x) * r.W
						v := float32(310-120*x+62*math.Sin(6*x+2*y)+110*y-130*x*x) * r.H / 320
						if i == 0 {
							path.MoveTo(u, v)
						} else {
							path.LineTo(u, v)
						}
					}
					p.StrokePath(&path, 1.3, s.RGBA(uint8(80+1.9*float64(j)), uint8(165-j), 245, 0.25))
				}
			}).Children(func() {
				place := func(x, y float32) s.Attr { return s.Of(s.Position(s.Absolute), s.Left(x), s.Top(y)) }
				shadow := s.Shadow(s.BoxShadow{Y: 14, Blur: 30, Color: s.RGBA(10, 8, 40, 0.34)})
				ui.Row().Style(place(36, 34), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Image(icon).Style(s.Width(66), s.Height(66))
					ui.Text("Ticker").Style(strong, s.FontSize(38), s.TextColor(s.Hex("#ffffff")))
				})
				ui.Text(a.t("macOS menu bar", "macOS 菜单栏")).Style(place(48, 125), s.FontSize(14), s.TextColor(s.Hex("#dedcfa")))
				ui.Box().Style(place(48, 150), s.Padding(6, 13), s.Radius(9), s.Background(s.RGBA(255, 255, 255, 0.17))).Children(func() {
					ui.Text(a.title()).Style(strong, s.FontSize(15), s.TextColor(s.Hex("#ffffff")))
				})
				ui.Text(a.t("Windows taskbar", "Windows 任务栏")).Style(place(48, 205), s.FontSize(14), s.TextColor(s.Hex("#dedcfa")))
				ui.Box().Style(place(48, 230), s.Width(float32(g.width)), s.Height(float32(g.height)), s.Radius(6), shadow).Children(func() { a.drawGrid(g, func() {}) })
				ui.Box().Style(place(330, 66), s.Width(panelWidth), s.Height(188), s.Radius(14), s.Background(s.Hex("#ffffff")), shadow).Children(a.panel)
			})
		}
		u := ui.NewTester(view, 370+panelWidth, 320)
		u.SetScale(2)
		u.Frame()
		f, e := os.Create("Assets/watchlist-" + lang + ".png")
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(f, u.Image()); e != nil {
			t.Fatal(e)
		}
		f.Close()
		u.Close()
	}
}
