package main

import (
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
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host + r.URL.Path {
		case "api.gold-api.com/price/XAU":
			calls++
			body = `{"symbol":"XAU","currency":"USD","price":2500.25,"updatedAt":"2026-04-01T00:30:00Z"}`

		case "fxapi.app/api/history/xau/usd/2026-03-31.json":
			body = `{"base":"XAU","target":"USD","date":"2026-03-31","rate":2500}`

		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	c := metalCache{}
	m, err := c.quotes([]string{"fx:XAU/USD"})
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
	m, err := c.quotes([]string{"fx:XAU/USD"})
	if err != nil || len(m) != 1 || m["fx:XAU/USD"].Value != 3000 || m["fx:XAU/USD"].Change != nil {
		t.Fatal(m, err)
	}
}
func TestLiveMetals(t *testing.T) {
	if os.Getenv("TICKER_LIVE") != "1" {
		t.Skip()
	}
	c := metalCache{}
	ids := []string{"fx:XAU/USD", "fx:XAG/USD"}
	m, err := c.quotes(ids)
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
