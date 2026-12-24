package main

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTrendSamples(t *testing.T) {
	pts := mergePoints([]point{{1, 5}, {87000, 5}, {87060, 6}}, []point{{87100, 7}, {87030, 3}, {87300, 8}, {87400, 9}, {87200, 0}}, 87300)
	if !slices.Equal(pts, []point{{87100, 7}, {87300, 8}}) {
		t.Fatal(pts)
	}
}

func TestChangeColors(t *testing.T) {
	a := sample()
	a.dir = filepath.Join(t.TempDir(), "settings.json")
	a.cfg.Language = "zh-Hans"
	verify := func(up, down s.Color) {
		for v, want := range map[float64]s.Color{1: up, -1: down, 0: s.Palette.Text} {
			if _, c := a.changeStyle(asset{}, quote{Change: &v}); c != want {
				t.Fatal(v, c)
			}
		}
	}
	red, green := s.RGB(234, 74, 73), s.RGB(31, 174, 110)
	verify(red, green)
	u := ui.NewTester(a.preferences, 740, 680)
	defer u.Close()
	if err := u.Click("外观"); err != nil {
		t.Fatal(err)
	}
	if err := u.Click("红涨绿跌"); err != nil {
		t.Fatal(err)
	}
	if err := u.ChooseMenuItem("绿涨红跌"); err != nil {
		t.Fatal(err)
	}
	verify(green, red)
	var saved config
	if !read(a.dir, &saved) || !saved.GreenUp {
		t.Fatal(saved)
	}
	shot(u, "colors")
}

func TestTrendPanel(t *testing.T) {
	a := sample()
	a.cfg.Language = "zh-Hans"
	a.keys.keys = []account{{"Demo", "test"}}
	a.last = "09:41"
	for i, v := range []float64{3, 4, 2, 4, 3, 6, 6, 9, 7, 5, 6, 3, 4, 6, 5, 8, 9, 12, 10, 11, 9, 10, 13, 12, 14} {
		a.history["bitcoin"] = append(a.history["bitcoin"], point{int64(i * 3600), 44533 - v})
		a.history["ethereum"] = append(a.history["ethereum"], point{int64(i * 3600), 1427 + v})
	}
	u := ui.NewTester(a.panel, panelWidth, float32(a.panelHeight()))
	defer u.Close()
	u.SetScale(2)
	u.Frame()
	if err := u.Hover("Ethereum"); err != nil {
		t.Fatal(err)
	}
	u.Frame()
	if !u.HasText("ETH · 24 小时") {
		t.Fatal(u.Texts())
	}
	shot(u, "trends")
	if err := u.Hover("Bitcoin"); err != nil || !u.HasText("BTC · 24 小时") {
		t.Fatal(err, u.Texts())
	}
	if err := u.Click("编辑"); err != nil || a.hasTrendPanel() {
		t.Fatal(err, u.Texts())
	}
}

func TestParallelBackfill(t *testing.T) {
	a := newApp()
	a.cfg.Menu = nil
	a.keys.keys = []account{{"Demo", "test"}}
	now := time.Now().Unix()
	for i := range 9 {
		id := fmt.Sprintf("coin%d", i)
		a.cfg.Menu = append(a.cfg.Menu, id)
		a.history[id] = []point{{now, 100}}
		a.prices[id] = quote{Value: 100}
	}
	prior := client.Transport
	defer func() { client.Transport = prior }()
	calls := make(chan string, 20)
	client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		calls <- req.URL.Path
		time.Sleep(100 * time.Millisecond)
		body := fmt.Sprintf(`{"prices":[[%d,95],[%d,97]]}`, (now-3600)*1000, (now-1800)*1000)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	callbacks := make(chan func(), 20)
	dispatch := func(fn func()) { callbacks <- fn }
	start := time.Now()
	a.backfill(dispatch)
	if a.chartLoads != 3 {
		t.Fatal(a.chartLoads)
	}
	for a.chartLoads > 0 {
		a.backfill(dispatch)
		if a.chartLoads > 3 {
			t.Fatal(a.chartLoads)
		}
		select {
		case done := <-callbacks:
			done()
		case <-time.After(2 * time.Second):
			t.Fatal("timed out")
		}
	}
	t.Logf("nine simulated 100ms responses in %v", time.Since(start))
	if len(calls) != 9 {
		t.Fatal(len(calls))
	}
	for _, id := range a.cfg.Menu {
		if len(a.history[id]) != 3 {
			t.Fatal(id, a.history[id])
		}
	}
	a.prices = map[string]quote{}
	if !a.hasTrendPanel() {
		t.Fatal("cached charts hidden pending price refresh")
	}
}

func TestMarketBackfillWithoutKeys(t *testing.T) {
	a := newApp()
	a.cfg.Menu = nil
	a.reindex()
	stock := asset{ID: "stock:usNVDA", Symbol: "NVDA", Name: "NVIDIA Corporation", Exchange: "nasdaq"}
	a.cfg.selectAsset(stock)
	a.cfg.selectAsset(forex[0])
	a.cache = t.TempDir() + "/"
	now := time.Now().Unix()
	legacy := map[string][]point{stock.ID: {{now - 1200, 1}, {now - 600, 2}, {now, 3}}}
	if err := save(a.cache+"trends.json", legacy); err != nil {
		t.Fatal(err)
	}
	a.loadTrends(now)
	if a.hasTrendPanel() {
		t.Fatal("legacy snapshots leaked into chart")
	}
	prior := client.Transport
	defer func() { client.Transport = prior }()
	client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		symbol := filepath.Base(req.URL.Path)
		start := now - 2400
		if symbol == "NVDA" {
			start = now/daySeconds*daySeconds - 36000
		}
		body := fmt.Sprintf(`{"chart":{"result":[{"meta":{"symbol":"%s"},"timestamp":[%d,%d,%d,%d,%d],"indicators":{"quote":[{"close":[140,141,140,142,141]}]}}]}}`, symbol, start, start+300, start+600, start+900, start+1200)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	callbacks := make(chan func(), 3)
	a.backfill(func(fn func()) { callbacks <- fn })
	for a.chartLoads > 0 {
		select {
		case done := <-callbacks:
			done()
		case <-time.After(2 * time.Second):
			t.Fatal("timeout")
		}
	}
	for _, id := range a.cfg.Menu {
		if !drawable(a.history[id]) {
			t.Fatal(id, a.history)
		}
		a.prices[id] = quote{Value: 141, Change: ptr(.25)}
	}
	u := ui.NewTester(a.panel, panelWidth, float32(a.panelHeight()))
	defer u.Close()
	u.SetScale(2)
	u.Frame()
	shot(u, "markets")
	a.history[forex[0].ID] = []point{{1, 1}, {2, 1}, {3, 1}}
	bump(a.rev)
	u.Frame()
	if err := u.Hover("USD/CNY"); err != nil || !u.HasText("USD/CNY · No chart") {
		t.Fatal(err, u.Texts())
	}
}
