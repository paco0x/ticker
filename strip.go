package main

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep long watchlists from growing across the entire taskbar. Each page
// follows watchlist order and rotates independently of quote refreshes.
type priceGrid struct {
	cells                        []string
	columns, rows, width, height int
}

func grid(parts []string, layout string, size, page int) priceGrid {
	if len(parts) == 0 || layout == "off" {
		return priceGrid{}
	}
	cols, rows := 2, 2
	if layout == "single" {
		cols = 1
	}
	if layout == "line" {
		rows = 1
	}
	cols = min(cols, len(parts))
	rows = min(rows, (len(parts)+cols-1)/cols)
	capacity := cols * rows
	start := page % ((len(parts) + capacity - 1) / capacity) * capacity
	longest := 0
	for _, p := range parts {
		longest = max(longest, utf8.RuneCountInString(p))
	}
	cell := max(74, min(196, (longest+1)*size*2/3+14))
	return priceGrid{parts[start:min(len(parts), start+capacity)], cols, rows, cell * cols, rows*(size+5) + 2}
}
func (a *app) drawGrid(g priceGrid, toggle func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(1), s.Radius(6), s.Background(s.RGB(34, 39, 50))).OnClick(toggle).ContextMenu(func(m *ui.Menu) {
		m.Item(a.t("Settings…", "设置…")).OnClick(a.open)
		m.Item(a.t("Refresh", "刷新")).OnClick(a.refresh)
		m.Item(a.t("Quit Ticker", "退出 Ticker")).OnClick(mygo.App.Quit)
	}).Children(func() {
		for row := 0; row < g.rows; row++ {
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center)).Children(func() {
				for col := 0; col < g.columns; col++ {
					i := row*g.columns + col
					if i >= len(g.cells) {
						break
					}
					sym, value, _ := strings.Cut(g.cells[i], " ")
					font := s.FontSize(float32(a.cfg.Appearance.Size))
					if a.cfg.Appearance.Bold {
						font = s.Of(font, s.FontWeight(s.Bold))
					}
					ui.Row().Style(s.Width(float32(g.width-2)/float32(g.columns)), s.Align(s.Center), s.Padding(0, 5), s.Gap(4), hover).Children(func() {
						ui.Text(sym).Style(font, s.NoWrap(true), s.TextColor(s.RGB(131, 206, 255)))
						ui.Text(value).Style(font, flex, s.TextAlign(s.End), s.TextColor(s.RGB(249, 251, 255)))
					})
				}
			})
		}
	})
}

// The taskbar can be docked on any edge. Keep the watchlist inside its work area.
func flyoutRect(anchor, area mygo.Rectangle, count, width int) mygo.Rectangle {
	w := min(width, area.Width)
	h := min(area.Height, 132+min(max(1, count), max(1, area.Height/56))*28)
	x := anchor.X + (anchor.Width-w)/2
	y := anchor.Y - h - 5
	if y < area.Y {
		y = anchor.Y + anchor.Height + 5
	}
	return mygo.Rectangle{X: max(area.X, min(x, area.X+area.Width-w)), Y: max(area.Y, min(y, area.Y+area.Height-h)), Width: w, Height: h}
}
func stripRect(g priceGrid, area, bar, notify mygo.Rectangle, above bool) mygo.Rectangle {
	w, h := min(g.width, area.Width), min(g.height, area.Height)
	top := bar.Y < area.Y
	x, y := area.X+area.Width-w-6, area.Y+area.Height-h-4
	if top {
		y = area.Y + 4
	}
	if bar.Width > bar.Height && notify.Width > 0 {
		x = notify.X - w - 5
		if notify.X < bar.X+bar.Width/2 {
			x = notify.X + notify.Width + 5
		}
		if !above && x >= area.X && x+w <= area.X+area.Width && bar.Height >= h {
			y = bar.Y + (bar.Height-h)/2
		}
	}
	return mygo.Rectangle{X: max(area.X, min(x, area.X+area.Width-w)), Y: y, Width: w, Height: h}
}
