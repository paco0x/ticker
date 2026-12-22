package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestSessionAndFX(t *testing.T) {
	now := int64(20000*daySeconds + 20*3600)
	first := now - daySeconds
	raw := []byte(fmt.Sprintf(`{"chart":{"result":[{"meta":{"symbol":"NVDA"},"timestamp":[%d,%d,%d,%d,%d,%d],"indicators":{"quote":[{"close":[5,8,null,9,10,11]}]}}]}}`, first, first+300, now-900, now-600, now-300, now))
	for _, fx := range []bool{true, false} {
		pts, err := parseYahooDay(raw, "NVDA", fx, now)
		if err != nil || !drawable(pts) || len(pts) != map[bool]int{true: 4, false: 3}[fx] {
			t.Fatal(fx, pts, err)
		}
	}
	if _, err := parseYahooDay(raw, "OTHER", false, now); err == nil {
		t.Fatal("wrong symbol")
	}
	if drawable([]point{{1, 1}, {2, 2}}) || drawable([]point{{1, 1}, {2, 1}, {3, 1}}) {
		t.Fatal("insufficient series")
	}
}

func TestTencentHoliday(t *testing.T) {
	b := []byte(`{"data":{"hk01810":{"data":[{"date":"20261218","data":["0930 25 1","0931 26 2","0940 25 5","1000 24 7"]},{"date":"20261217","data":["1559 20 1"]}]}}}`)
	now := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC).Unix()
	pts, err := parseTencentDay(b, "hk01810", now)
	if err != nil || len(pts) != 3 || pts[0].Price != 26 || pts[0].Time != time.Date(2026, 12, 18, 1, 31, 0, 0, time.UTC).Unix() {
		t.Fatal(pts, err)
	}
	a := newApp()
	a.cache = t.TempDir() + "/"
	a.cfg.Menu = []string{"stock:hk01810", "fx:USD/CNY"}
	for _, id := range a.cfg.Menu {
		a.history[id] = pts
	}
	a.saveTrends()
	clear(a.history)
	a.loadTrends(now)
	if !drawable(a.history[a.cfg.Menu[0]]) || drawable(a.history[a.cfg.Menu[1]]) {
		t.Fatal(a.history)
	}
}

func TestLiveIntraday(t *testing.T) {
	if os.Getenv("TICKER_LIVE_INTRADAY") != "1" {
		t.Skip()
	}
	for _, x := range []asset{{Exchange: "nasdaq", Symbol: "NVDA"}, {Exchange: "hk", Symbol: "01810"}, {Exchange: "sh", Symbol: "600519"}, {Exchange: "sz", Symbol: "000001"}, {Exchange: "bj", Symbol: "920799"}, forex[0]} {
		pts, e := x.marketHistory()
		if e != nil || !drawable(pts) {
			t.Errorf("%s %d %v", x.Symbol, len(pts), e)
			continue
		}
		t.Log(x.Symbol, len(pts), time.Unix(pts[0].Time, 0), time.Unix(pts[len(pts)-1].Time, 0))
	}
}
