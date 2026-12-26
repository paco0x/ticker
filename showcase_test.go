package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

// Use fixed percentage moves and a seeded bridge between samples, so both
// locales show the same five-minute paths and matching final quotes.
func showcasePrices(a *app) {
	a.cfg.Mode = "manual"
	a.cfg.Menu = nil
	rng := rand.New(rand.NewPCG(42, 17))
	for _, row := range []struct {
		x     asset
		price float64
		moves []float64
	}{
		{defaults[0], 67582, []float64{0, -.4, .1, .4, .1, -.2, -.9, -.6, .1, .4, .2, .8, .9, .6, 1.3, 2.1, 1.8, 1.9, 1.5, 1.6, 2.2, 2.6, 2.3, 2.5, 2.8}},
		{defaults[1], 3521, []float64{0, .5, .4, .8, .1, -.5, -.3, -.9, -.7, -.1, -.4, -.8, -1.6, -1.2, -1.4}},
		{asset{ID: "solana", Symbol: "sol", Name: "Solana"}, 152.36, []float64{0, .5, .3, 1.7, 1.3, 1.6, .6, 1.2, 2.8, 3, 2.7, 3.2}},
		{asset{ID: "stock:usNVDA", Symbol: "NVDA", Name: "NVIDIA", Exchange: "nasdaq"}, 141.44, []float64{0, -1, -1.3, -.8, -1.4, -1.1, -.4, -.6, -.3, -.7}},
	} {
		id := row.x.ID
		a.index[id] = row.x
		a.cfg.Menu = append(a.cfg.Menu, id)
		delta := row.moves[len(row.moves)-1]
		a.prices[id] = quote{Value: row.price, Change: &delta}
		steps := 288
		if row.x.Exchange != "" {
			steps = 78
		}
		for i := 0; i <= steps; i++ {
			pos := float64(i*(len(row.moves)-1)) / float64(steps)
			j := min(int(pos), len(row.moves)-2)
			f := pos - float64(j)
			move := row.moves[j]*(1-f) + row.moves[j+1]*f
			move += math.Sin(f*math.Pi) * rng.NormFloat64() * .045 * math.Abs(delta)
			a.history[id] = append(a.history[id], point{int64(i * 300), row.price * (100 + move) / (100 + delta)})
		}
	}
}

// Recreate the system tray with synthetic data and no personal app icons.
func showcaseTaskbar(a *app, g priceGrid) {
	ink := s.Hex("#1a1a1a")
	ui.Row().Style(s.Width(235), s.Height(48), s.Align(s.Center), s.Radius(9),
		ui.GradientFill(ui.LinearGradient{From: s.Hex("#e6eafa"), To: s.Hex("#dcecf8"), Angle: 90})).Children(func() {
		ui.Box().Style(s.Width(79), s.Height(float32(g.height))).Children(func() {
			a.drawGridOn(g, func() {}, true, false)
		})
		ui.Box().Style(s.Width(76), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
			line := func(coords ...float32) {
				var path ui.Path
				path.MoveTo(r.X+coords[0], r.Y+coords[1])
				for i := 2; i < len(coords); i += 2 {
					path.LineTo(r.X+coords[i], r.Y+coords[i+1])
				}
				p.StrokePath(&path, 1.15, ink)
			}
			arc := func(cx, cy, radius, angle float64) {
				var points []float32
				for i := -8; i <= 8; i++ {
					t := angle + float64(i)*math.Pi/32
					points = append(points, float32(cx+radius*math.Cos(t)), float32(cy+radius*math.Sin(t)))
				}
				line(points...)
			}
			line(10, 14, 15, 9, 20, 14)
			for _, radius := range []float64{4, 7, 10} {
				arc(38, 17, radius, -math.Pi/2)
			}
			line(37, 16.5, 39, 16.5)
			line(53, 10, 56, 10, 60, 6.5, 60, 17.5, 56, 14, 53, 14, 53, 10)
			for _, radius := range []float64{3, 5.5, 8} {
				arc(60, 12, radius, 0)
			}
		})
		ui.Column().Style(s.Grow(1), s.Padding(0, 12, 2, 0), s.Align(s.End)).Children(func() {
			for _, text := range []string{a.t("9:41 AM", "09:41"), a.t("12/26/2026", "2026/12/26")} {
				ui.Text(text).Style(s.Height(16), s.Font("Segoe UI Variable Text"), s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(ink))
			}
		})
	})
}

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
		a.keys.keys = []account{{"Demo", "sample"}}
		showcasePrices(a)
		height := float32(a.panelHeight())
		canvasHeight := height + 80
		a.cfg.Language = lang
		a.cfg.Bar = []string{"bitcoin", "ethereum"}
		a.last = "09:41"
		a.cfg.Appearance.Size = 12
		a.cfg.Appearance.Style = "ticker"
		g := grid(a.pinned(), "single", a.cfg.Appearance.Size, 0)
		a.cfg.Appearance.Style = "short"
		view := func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), ui.GradientFill(ui.LinearGradient{From: s.Hex("#101739"), To: s.Hex("#622380"), Angle: 112})).Draw(func(p *ui.Painter, r ui.Rect) {
				for j := 0; j < 90; j++ {
					var path ui.Path
					for i := 0; i <= 240; i++ {
						x, y := float64(i)/240, float64(j)/90
						u := float32(x) * r.W
						v := float32(310-120*x+62*math.Sin(6*x+2*y)+110*y-130*x*x) * r.H / 436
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
				ui.Row().Style(place(36, 56), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Image(icon).Style(s.Width(66), s.Height(66))
					ui.Text("Ticker").Style(strong, s.FontSize(38), s.TextColor(s.Hex("#ffffff")))
				})
				ui.Text(a.t("macOS menu bar", "macOS 菜单栏")).Style(place(48, 153), s.FontSize(14), s.TextColor(s.Hex("#dedcfa")))
				ui.Box().Style(place(48, 178), s.Padding(6, 13), s.Radius(9), s.Background(s.RGBA(255, 255, 255, 0.17))).Children(func() {
					ui.Text(a.title()).Style(strong, s.FontSize(15), s.TextColor(s.Hex("#ffffff")))
				})
				ui.Text(a.t("Windows taskbar", "Windows 任务栏")).Style(place(48, 239), s.FontSize(14), s.TextColor(s.Hex("#dedcfa")))
				ui.Box().Style(place(48, 264), s.Radius(9), s.Overflow(s.Clip), shadow).Children(func() { showcaseTaskbar(a, g) })
				ui.Box().Style(place(330, 40), s.Width(panelWidth), s.Height(height), s.Radius(16), s.Overflow(s.Clip), s.Background(s.Hex("#f8f8fa")), shadow).Children(a.panel)
			})
		}
		u := ui.NewTester(view, 370+panelWidth, canvasHeight)
		u.SetScale(2)
		u.Frame()
		if err := u.Hover("Bitcoin"); err != nil {
			t.Fatal(err)
		}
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

func TestWatchlistLayout(t *testing.T) {
	a := sample()
	a.keys.keys = []account{{"Demo", "sample"}}
	a.last = "09:41:17"
	showcasePrices(a)
	u := ui.NewTester(a.panel, panelWidth, float32(a.panelHeight()))
	defer u.Close()
	u.SetScale(2)
	u.Frame()
	shot(u, "watchlist")
	symbol, hasSymbol := u.Find("ETH")
	name, _ := u.Find("Ethereum")
	price, hasPrice := u.Find("$3,521")
	change, _ := u.Find("-1.4%")
	if !hasSymbol || !hasPrice || u.HasText("Watchlist") || name.Y <= symbol.Y || name.X != symbol.X || change.Y <= price.Y || price.X <= name.X {
		t.Fatal(symbol, name, price, change, u.Texts())
	}
	u.SetDark(true)
	u.Frame()
	shot(u, "watchlist-dark")
}

func TestWatchlistScroll(t *testing.T) {
	a := sample()
	a.keys.keys = []account{{"Demo", "sample"}}
	showcasePrices(a)
	for _, x := range forex[:13] {
		a.index[x.ID] = x
		a.cfg.Menu = append(a.cfg.Menu, x.ID)
	}
	u := ui.NewTester(a.panel, panelWidth, 600)
	defer u.Close()
	u.Frame()
	footer, _ := u.Find("Settings")
	if last, ok := u.Find(a.detail(forex[12])); ok && last.Y < footer.Y {
		t.Fatal("last row already visible", last)
	}
	shot(u, "long")
	u.Scroll(ui.Point{X: 100, Y: 220}, 0, 1000)
	u.Frame()
	last, ok := u.Find(a.detail(forex[12]))
	after, _ := u.Find("Settings")
	if !ok || last.Y < 140 || last.Y+last.H > footer.Y || footer != after {
		t.Fatal(last, footer, after, u.Texts())
	}
}
