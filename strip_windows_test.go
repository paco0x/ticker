package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestClockMarkup(t *testing.T) {
	ap := initial().Appearance
	g := grid([]string{"BTC 48,939", "ETH 1,557", "A&B <1"}, "double", ap.Size, 0)
	x := clockMarkup(g, ap, false)
	if strings.Count(x, "{StaticResource CaptionTextBlockStyle}") != 6 ||
		strings.Contains(x, "FontSize=") || strings.Contains(x, "FontWeight=") ||
		!strings.Contains(x, "A&amp;B") || !strings.Contains(x, "&lt;1") {
		t.Fatal(x)
	}
	ap.Size, ap.Bold = 14, true
	x = clockMarkup(g, ap, true)
	for _, attr := range []string{`FontWeight="Bold"`, `FontSize="14"`, `RequestedTheme="Dark"`, `TextAlignment="Right"`} {
		if !strings.Contains(x, attr) {
			t.Fatal(attr, x)
		}
	}
}

func TestTaskbarClockLayout(t *testing.T) {
	a := sample()
	ap := a.cfg.Appearance
	if ap.Size != 12 || ap.Bold || ap.Style != "ticker" || a.cfg.TrayLayout != "single" {
		t.Fatal(ap, a.cfg.TrayLayout)
	}
	g := grid([]string{"BTC 48,921", "ETH 1,558"}, a.cfg.TrayLayout, ap.Size, 0)
	u := ui.NewTester(func() { a.drawGridOn(g, func() {}, true, false) }, float32(g.width), float32(g.height))
	defer u.Close()
	u.SetScale(1.5)
	u.Frame()
	top, ok := u.Find("48,921")
	bottom, ok2 := u.Find("1,558")
	if !ok || !ok2 || bottom.Y-top.Y != 16 || top.X+top.W != bottom.X+bottom.W {
		t.Fatal(top, bottom)
	}
}

func TestTaskbarDigitWidths(t *testing.T) {
	a := sample()
	for _, bold := range []bool{false, true} {
		a.cfg.Appearance.Size = 12
		a.cfg.Appearance.Bold = bold
		var widths []float32
		for _, digit := range "0123456789" {
			price := strings.Repeat(string(digit), 5)
			g := grid([]string{"III " + price, "WWW 1,234"}, "single", 12, 0)
			u := ui.NewTester(func() { a.drawGridOn(g, func() {}, true, false) }, float32(g.width), float32(g.height))
			u.SetScale(1.5)
			u.Frame()
			p, ok := u.Find(price)
			n, _ := u.Find("III")
			w, _ := u.Find("WWW")
			u.Close()
			if !ok || p.W == 0 || n.W >= w.W {
				t.Fatal(price, p, n, w)
			}
			widths = append(widths, p.W)
		}
		t.Logf("bold=%t, widths of five repeated digits (0–9): %v", bold, widths)
		for _, width := range widths {
			if width != widths[0] {
				t.Errorf("unequal price widths: %v", widths)
				break
			}
		}
	}
}
