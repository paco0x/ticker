package main

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMetalCatalog(t *testing.T) {
	for term, n := range map[string]int{"黄金": 1, "白银": 1, "xauusd": 1, "XAU/CNY": 0, "XAG/USD": 1, "silver": 1} {
		matches := search(forex, term, "fx", true)
		if len(matches) != n {
			t.Fatal(term, matches)
		}
		for _, x := range matches {
			if x.quoteGroup() != "metal" || x.kind() != "fx" || x.price(3636.98999, true) != "3,636.99" || x.detailURL() == "" {
				t.Fatal(x)
			}
		}
	}
}

func TestMetalQuotes(t *testing.T) {
	old := client.Transport
	defer func() { client.Transport = old }()
	calls := 0
	var spot quote
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host + r.URL.Path {
		case "api.gold-api.com/price/XAU":
			calls++
			body = `{"symbol":"XAU","currency":"USD","price":2500.25,"updatedAt":"2026-04-01T00:30:00Z"}`

		case "fxapi.app/api/history/xau/usd/2026-03-31.json":
			if spot.Value != 2500.25 || spot.Stamp == "" || spot.Change != nil {
				t.Fatal("expected spot before reference lookup", spot)
			}
			body = `{"base":"XAU","target":"USD","date":"2026-03-31","rate":2500}`

		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	c := metalCache{}
	m, err := c.quotes([]string{"fx:XAU/USD"}, func(id string, q quote) {
		if id == "fx:XAU/USD" {
			spot = q
		}
	})
	if err != nil || calls != 1 || m["fx:XAU/USD"].Value != 2500.25 {
		t.Fatal(err, calls, m)
	}
	for _, q := range m {
		if q.Change == nil || math.Abs(*q.Change-0.01) > 1e-8 {
			t.Fatal(q)
		}
	}
	a := sample()
	a.cfg.Menu = []string{"fx:XAU/USD"}
	a.reindex()
	now := time.Now().Unix()
	a.retryChart["fx:XAU/USD"] = now + 300
	for _, dt := range []int64{-600, -300, 0} {
		m["fx:XAU/USD"] = quote{Value: 2500 + float64(dt)/300}
		a.recordTrends(m, now+dt)
	}
	if a.chartLoads != 0 || !drawable(a.history["fx:XAU/USD"]) {
		t.Fatal(a.history)
	}
}
func TestMetalReferenceUnavailable(t *testing.T) {
	old := client.Transport
	defer func() { client.Transport = old }()
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "fxapi.app" {
			return nil, io.ErrUnexpectedEOF
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"currency":"USD","symbol":"XAU","price":3000,"updatedAt":"2026-04-01T00:30:00Z"}`))}, nil
	})
	c := metalCache{}
	m, err := c.quotes([]string{"fx:XAU/USD"}, nil)
	if err != nil || len(m) != 1 || m["fx:XAU/USD"].Value != 3000 || m["fx:XAU/USD"].Change != nil {
		t.Fatal(m, err)
	}
}
func TestMetalSession(t *testing.T) {
	raw := []byte(`{"minLine_1d":[
		["2026-12-24","99","LIFFE","","23:59","100","0","0","99","2026-12-24 23:59:00"],
		["00:00","101","0","0","99","2026-12-25 00:00:00"],
		["00:04","102","0","0","99","2026-12-25 00:04:00"],
		["00:05","103","0","0","99","2026-12-25 00:05:00"],
		["00:10","NaN","0","0","99","2026-12-25 00:10:00"],
		["00:15","987","0","0","99","2026-12-28 00:15:00"],[]]}`)
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC).Unix()
	pts, err := parseMetalSession(raw, now)
	if err != nil || len(pts) != 3 || pts[0].Price != 100 || pts[1].Price != 102 || pts[2].Time != time.Date(2026, 12, 24, 16, 5, 0, 0, time.UTC).Unix() {
		t.Fatal(pts, err)
	}
	if _, err := parseMetalSession(raw, now+6*daySeconds); err == nil {
		t.Fatal("accepted stale session")
	}
}

func TestMetalChartFallback(t *testing.T) {
	old := client.Transport
	defer func() { client.Transport = old }()
	a := newApp()
	const id = "fx:XAU/USD"
	a.cfg.Menu = []string{id}
	a.reindex()
	now := time.Now()
	a.history[id] = []point{{now.Unix(), 123}}
	var rows []string
	for i := 3; i > 0; i-- {
		at := now.In(beijingTime).Add(-time.Duration(i) * 5 * time.Minute)
		rows = append(rows, fmt.Sprintf(`["%s","%d","0","0","0","%s"]`, at.Format("15:04"), i, at.Format(time.DateTime)))
	}
	for _, fail := range []bool{false, true} {
		client.Transport = transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "stock2.finance.sina.com.cn" || r.URL.Query().Get("symbol") != "XAU" {
				t.Error(r.URL)
			}
			if fail {
				return nil, io.ErrUnexpectedEOF
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"minLine_1d":[` + strings.Join(rows, ",") + `]}`))}, nil
		})
		delete(a.retryChart, id)
		callback := make(chan func(), 1)
		a.backfill(func(f func()) { callback <- f })
		select {
		case f := <-callback:
			f()
		case <-time.After(2 * time.Second):
			t.Fatal("missing backfill")
		}
		if a.hasTrendPanel() == fail || len(a.history[id]) != 1 || a.history[id][0].Price != 123 || (fail && a.chartPoints(id)[0].Price != 123) {
			t.Fatal(a.chartPoints(id))
		}
	}
}

func TestLiveMetalCharts(t *testing.T) {
	if os.Getenv("TICKER_LIVE") != "1" {
		t.Skip()
	}
	for _, id := range []string{"fx:XAU/USD", "fx:XAG/USD"} {
		pts, err := (asset{ID: id}).marketHistory()
		if err != nil || !drawable(pts) {
			t.Errorf("%s: %v", id, err)
			continue
		}
		first, last := pts[0], pts[len(pts)-1]
		t.Log(id, len(pts), time.Unix(first.Time, 0).In(beijingTime), time.Unix(last.Time, 0).In(beijingTime), last.Price)
	}
}

func TestLiveMetals(t *testing.T) {
	if os.Getenv("TICKER_LIVE") != "1" {
		t.Skip()
	}
	c := metalCache{}
	ids := []string{"fx:XAU/USD", "fx:XAG/USD"}
	m, err := c.quotes(ids, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		q := m[id]
		if q.Value <= 0 || q.Change == nil || q.Stamp == "" {
			t.Fatal(id, q)
		}
		t.Logf("%s %.4f %.3f%% %s", id, q.Value, *q.Change, q.Stamp)
	}
}
