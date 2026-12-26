package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) changeStyle(x asset, q quote) (string, s.Color) {
	if q.Change == nil {
		return "—", s.Palette.Text
	}
	v := *q.Change
	digits := 1
	if x.kind() == "fx" {
		digits = 2
	}
	c := s.Palette.Text
	if v != 0 {
		if (v > 0) == a.cfg.GreenUp {
			c = s.RGB(31, 174, 110)
		} else {
			c = s.RGB(234, 74, 73)
		}
	}
	return fmt.Sprintf("%+.*f%%", digits, v), c
}

// Two samples can only produce a straight line. Flat snapshots also
// give no information about the path between quotes.
func drawable(pts []point) bool {
	if len(pts) < 3 {
		return false
	}
	for _, p := range pts[1:] {
		if p.Price != pts[0].Price {
			return true
		}
	}
	return false
}

func (a *app) chartPoints(id string) []point {
	if pts := a.metalCharts[id]; len(pts) > 0 {
		return pts
	}
	return a.history[id]
}

func (a *app) hasTrendPanel() bool {
	if a.editing {
		return false
	}
	for _, id := range a.cfg.Menu {
		if drawable(a.chartPoints(id)) {
			return true
		}
	}
	return false
}

func (a *app) trendPanel() {
	items := a.items()
	ui.DynamicOn(a.focus.Get, func(id string) {
		x := items[0]
		for _, item := range items {
			if item.ID == id {
				x = item
				break
			}
		}
		pts := a.chartPoints(x.ID)
		q := a.prices[x.ID]
		delta, c := a.changeStyle(x, q)
		period := a.t("No chart", "暂无走势")
		if drawable(pts) {
			mins := (pts[len(pts)-1].Time - pts[0].Time + 30) / 60
			if mins >= 60 {
				period = fmt.Sprintf(a.t("%d h", "%d 小时"), (mins+30)/60)
			} else {
				period = fmt.Sprintf(a.t("%d min", "%d 分钟"), max(1, mins))
			}
		} else if metalSymbol(x.ID) != "" && q.Value > 0 {
			period = a.t("Sampling…", "采集中…")
		}
		if len(a.metalCharts[x.ID]) > 0 {
			period = "CFD " + time.Unix(pts[len(pts)-1].Time, 0).In(beijingTime).Format("01-02")
		} else if x.Exchange != "" && drawable(pts) {
			period = time.Unix(pts[len(pts)-1].Time, 0).UTC().Format("01-02")
		} else if q.Value <= 0 && drawable(pts) {
			period = a.t("Cached", "缓存走势")
		}
		ui.Row().Style(line, s.Height(80), s.Padding(0, 5)).Children(func() {
			ui.Column().Style(s.Width(140), s.Gap(3)).Children(func() {
				ui.Text(x.label(a.zh()) + " · " + period).Style(muted)
				ui.Text(x.price(q.Value, false)).Style(strong, s.FontSize(22))
				basis := a.t("24h change", "24 小时涨跌幅")
				if x.kind() == "fx" {
					basis = a.t("Change vs. previous day (UTC)", "对比前一日参考价（UTC）")
				} else if x.Exchange != "" {
					basis = a.t("Change vs. previous close", "对比前收盘价")
				}
				ui.Text(delta).Style(panelLabel, s.TextColor(c)).Tooltip(basis)
			})
			if !drawable(pts) {
				ui.Text(a.detail(x)).Style(muted, flex, s.TextAlign(s.End))
				return
			}
			ui.Box().Style(s.Grow(1), s.Height(71), s.Margin(0, 6, 0, 0)).Draw(func(p *ui.Painter, r ui.Rect) { drawTrend(p, r, pts, c, true) })
		})
	})
}

func drawTrend(p *ui.Painter, r ui.Rect, pts []point, c s.Color, large bool) {
	if !drawable(pts) {
		return
	}
	lo, hi := pts[0].Price, pts[0].Price
	for _, pt := range pts {
		lo = min(lo, pt.Price)
		hi = max(hi, pt.Price)
	}
	first, last := pts[0].Time, pts[len(pts)-1].Time
	var line ui.Path
	var x, y float32
	for i, pt := range pts {
		x = r.X + 3 + (r.W-6)*float32(pt.Time-first)/float32(last-first)
		y = r.Y + r.H/2
		if hi > lo {
			y = r.Y + 3 + (r.H-6)*float32((hi-pt.Price)/(hi-lo))
		}
		if i == 0 {
			line.MoveTo(x, y)
		} else {
			line.LineTo(x, y)
		}
	}
	width, radius := float32(1.25), float32(2)
	if large {
		width, radius = 1.55, 3
	}
	p.StrokePath(&line, width, c)
	p.Fill(ui.Rect{X: x - radius, Y: y - radius, W: radius * 2, H: radius * 2}, c, radius)
	line.LineTo(x, r.Y+r.H).LineTo(r.X+3, r.Y+r.H).Close()
	p.FillPathGradient(&line, ui.LinearGradient{Angle: 180, From: c.Alpha(.18), To: c.Alpha(0)})
}
