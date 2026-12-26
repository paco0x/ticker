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
	width := cell * cols
	if rows == 1 && cols == 2 {
		// Reserve space for the widest page without stretching short quotes.
		width = 0
		for i := 0; i < len(parts); i += capacity {
			line := strings.Join(parts[i:min(i+capacity, len(parts))], "   ")
			width = max(width, utf8.RuneCountInString(line)*size*2/3+12)
		}
		width = min(width, cell*cols)
	}
	// Match the taskbar clock's 16 DIP row pitch at the default 12 DIP size.
	return priceGrid{parts[start:min(len(parts), start+capacity)], cols, rows, width, rows*(size+4) + 2}
}
func (a *app) drawGridOn(g priceGrid, toggle func(), dark bool) {
	price := s.RGB(255, 255, 255)
	if !dark {
		price = s.RGB(26, 26, 26)
	}
	// Align the first baseline with the clock without changing row pitch.
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 1, 2, 1), s.Background(s.Transparent)).OnClick(toggle).ContextMenu(func(m *ui.Menu) {
		m.Item(a.t("Settings…", "设置…")).OnClick(a.open)
		m.Item(a.t("Refresh", "刷新")).OnClick(a.refresh)
		m.Item(a.t("Quit Ticker", "退出 Ticker")).OnClick(mygo.App.Quit)
	}).Children(func() {
		font := s.Of(s.Font("Segoe UI Variable Text"), s.FontSize(float32(a.cfg.Appearance.Size)), s.FontFeatures("tnum"))
		if a.cfg.Appearance.Bold {
			font = s.Of(font, s.FontWeight(s.Bold))
		}
		if g.rows == 1 && g.columns == 2 {
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center)).Children(func() {
				ui.Text(strings.Join(g.cells, "   ")).Style(font, flex, s.TextAlign(s.End), s.TextColor(price))
			})
			return
		}
		// Size each column to its widest entry. Leave spare space on the
		// left so the last digit stays next to the neighboring widget.
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Gap(12)).Children(func() {
			for col := 0; col < min(g.columns, len(g.cells)); col++ {
				ui.Row().Style(s.Height(s.Fill), s.Gap(4)).Children(func() {
					for _, edge := range []s.Alignment{s.Start, s.End} {
						ui.Column().Style(s.Height(s.Fill), s.Align(edge)).Children(func() {
							for row := 0; row < g.rows; row++ {
								var label, quote string
								if i := row*g.columns + col; i < len(g.cells) {
									label, quote, _ = strings.Cut(g.cells[i], " ")
								}
								if edge == s.End {
									label = quote
								}
								ui.Row().Style(s.Grow(1), s.Height(0), s.Align(s.Center)).Children(func() {
									ui.Text(label).Style(font, s.NoWrap(true), s.TextColor(price))
								})
							}
						})
					}
				})
			}
		})
	})
}

// The taskbar can be docked on any edge. Keep the watchlist inside its work area.
func flyoutRect(anchor, area mygo.Rectangle, height, width int) mygo.Rectangle {
	w := min(width, area.Width)
	h := min(height, area.Height*9/10)
	x := anchor.X + (anchor.Width-w)/2
	y := anchor.Y - h - 5
	if y < area.Y {
		y = anchor.Y + anchor.Height + 5
	}
	return mygo.Rectangle{X: max(area.X, min(x, area.X+area.Width-w)), Y: max(area.Y, min(y, area.Y+area.Height-h)), Width: w, Height: h}
}

// Walk away from the notification area until the entire strip fits.
// Each collision moves the candidate past at least one more widget.
func freeStripSlot(r, bar, tray mygo.Rectangle, widgets []mygo.Rectangle) (mygo.Rectangle, bool) {
	right := tray.X >= bar.X+bar.Width/2
	for r.X >= bar.X && r.X+r.Width <= bar.X+bar.Width {
		start := r.X
		for _, w := range widgets {
			if w.Width <= 0 || w.Height <= 0 || w.Y >= r.Y+r.Height || w.Y+w.Height <= r.Y {
				continue
			}
			if r.X+r.Width+5 <= w.X || r.X >= w.X+w.Width+5 {
				continue
			}
			if right {
				r.X = w.X - r.Width - 5
			} else {
				r.X = w.X + w.Width + 5
			}
		}
		if start == r.X {
			return r, true
		}
	}
	return r, false
}

func stripRect(g priceGrid, bar, tray mygo.Rectangle) (mygo.Rectangle, bool) {
	if bar.Width <= bar.Height || g.width <= 0 || g.height <= 0 || g.height > bar.Height ||
		tray.Width <= 0 || tray.Height <= 0 || tray.Y >= bar.Y+bar.Height || tray.Y+tray.Height <= bar.Y ||
		tray.X >= bar.X+bar.Width || tray.X+tray.Width <= bar.X {
		return mygo.Rectangle{}, false
	}
	x := tray.X - g.width - 5
	if tray.X < bar.X+bar.Width/2 {
		x = tray.X + tray.Width + 5
	}
	r := mygo.Rectangle{X: x, Y: bar.Y + (bar.Height-g.height)/2, Width: g.width, Height: g.height}
	return r, x >= bar.X && x+g.width <= bar.X+bar.Width
}
