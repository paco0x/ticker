package main

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

type point struct {
	Time  int64
	Price float64
}

const daySeconds = 24 * 60 * 60

// Keep the last actual quote in each five-minute bucket, including after a backfill.
func mergePoints(old, incoming []point, now int64) []point {
	all := slices.Concat(old, incoming)
	slices.SortStableFunc(all, func(a, b point) int { return cmp.Compare(a.Time, b.Time) })
	out := all[:0]
	for _, p := range all {
		if p.Time <= now-daySeconds || p.Time > now || p.Price <= 0 {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Time/300 == p.Time/300 {
			out[n-1] = p
		} else {
			out = append(out, p)
		}
	}
	return out
}

// Old stock/FX caches contained repeated local snapshots, not exchange bars.
type trendCache struct{ Series map[string][]point }

func (a *app) loadTrends(now int64) {
	var cache trendCache
	path := a.cache + "trends.json"
	if !read(path, &cache) {
		return
	}
	legacy := cache.Series == nil
	if legacy {
		if !read(path, &cache.Series) {
			return
		}
	}
	for _, id := range a.cfg.Menu {
		pts := cache.Series[id]
		if legacy && marketID(id) {
			continue
		}
		if strings.HasPrefix(id, "stock:") {
			a.history[id], _ = latestSession(pts, now)
		} else {
			a.history[id] = mergePoints(nil, pts, now)
		}
	}
}
func marketID(id string) bool { return strings.HasPrefix(id, "stock:") || strings.HasPrefix(id, "fx:") }

func (a *app) saveTrends() {
	if a.cache != "" {
		_ = save(a.cache+"trends.json", trendCache{a.history})
	}
}

func (a *app) recordTrends(m map[string]quote, now int64) {
	for _, id := range a.cfg.Menu {
		if q, ok := m[id]; ok && q.Value > 0 && (!marketID(id) || metalSymbol(id) != "") {
			a.history[id] = mergePoints(a.history[id], []point{{now, q.Value}}, now)
		}
	}
	a.saveTrends()
	a.backfill(mygo.RunOnMain)
}

// A day with a long sleep or network outage still needs a backfill.
func completeDay(pts []point, now int64) bool {
	if len(pts) < 24 || pts[0].Time > now-23*3600 {
		return false
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].Time-pts[i-1].Time > 3900 {
			return false
		}
	}
	return true
}

func (r *ring) dailyHistory(id string) ([]point, error) {
	var result struct{ Prices [][2]float64 }
	if err := r.get("coins/"+url.PathEscape(id)+"/market_chart?vs_currency=usd&days=1", &result); err != nil {
		return nil, err
	}
	pts := make([]point, 0, len(result.Prices))
	for _, p := range result.Prices {
		pts = append(pts, point{int64(p[0] / 1000), p[1]})
	}
	return pts, nil
}

const chartConcurrency = 3

// Only the HTTP requests run off the UI thread. Refill a free slot as
// soon as a response arrives, even if another request is still pending.
func (a *app) backfill(dispatch func(func())) {
	r := a.keys
	now := time.Now().Unix()
	if a.chartLoads >= chartConcurrency {
		return
	}
	for _, x := range a.items() {
		id := x.ID
		if x.kind() == "fx" {
			pts := a.history[id]
			if len(pts) > 0 && pts[0].Time <= now-daySeconds {
				a.history[id] = mergePoints(nil, pts, now)
			}
		}
		source := x.chartSource()
		crypto := source == "CoinGecko"
		if now < a.retryChart[id] || now < a.chartPauseUntil[source] {
			continue
		}
		if crypto && (len(r.keys) == 0 || a.prices[id].Value <= 0 || id == "." || id == ".." || completeDay(a.history[id], now)) {
			continue
		}
		a.chartLoads++
		// Reserve the ID before dispatch so concurrent quote refreshes skip it.
		a.retryChart[id] = now + 300
		go func() {
			var incoming []point
			var err error
			if crypto {
				incoming, err = r.dailyHistory(id)
			} else {
				incoming, err = x.marketHistory()
			}
			dispatch(func() {
				a.chartLoads--
				if !crypto || a.keys == r {
					now := time.Now().Unix()
					if failure, ok := err.(httpFailure); ok && failure.code == 429 {
						a.chartPauseUntil[source] = now + 60
						a.retryChart[id] = a.chartPauseUntil[source]
					}
					fallback := source == "Sina" && len(a.metalCharts[id]) > 0
					if (err == nil || fallback) && slices.Contains(a.cfg.Menu, id) {
						hadPanel := a.hasTrendPanel()
						if source == "Sina" {
							// Keep reference CFD prices separate from local spot samples.
							// Failed requests revert to the local series.
							a.metalCharts[id] = incoming
						} else if crypto {
							a.history[id] = mergePoints(incoming, a.history[id], now)
							a.retryChart[id] = now + 6*3600
						} else {
							a.history[id] = incoming
						}
						if hadPanel != a.hasTrendPanel() && a.win != nil && a.win.IsVisible() {
							a.position()
						}
						bump(a.rev)
					}
				}
				a.backfill(dispatch)
				if a.chartLoads == 0 {
					a.saveTrends()
				}
			})
		}()
		if a.chartLoads >= chartConcurrency {
			return
		}
	}
}
