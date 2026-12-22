package main

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCoinGeckoRequests(t *testing.T) {
	prior := client.Transport
	defer func() { client.Transport = prior }()
	r := &ring{keys: []account{{"Demo", "first"}, {"Demo", "second"}, {"Pro", "third"}}}
	n := 0
	client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		k := r.keys[n%3]
		n++
		host := "api.coingecko.com"
		if k.Plan == "Pro" {
			host = "pro-api.coingecko.com"
		}
		if req.URL.Host != host || req.Header.Get("x-cg-"+k.Plan+"-api-key") != k.Key || strings.Contains(req.URL.String(), k.Key) {
			t.Fatalf("incorrect request %d", n)
		}
		body := "{\"bitcoin\":{\"usd\":44519,\"usd_24h_change\":-2.1,\"usd_market_cap\":12345}}"
		if req.URL.Path == "/api/v3/coins/list" {
			body = "[{\"id\":\"bitcoin\",\"name\":\"Bitcoin\",\"symbol\":\"btc\"}]"
		} else if req.URL.Path != "/api/v3/simple/price" || req.URL.Query().Get("ids") != "bitcoin" {
			t.Fatal(req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	var xs []asset
	if e := r.get("coins/list", &xs); e != nil || len(xs) != 1 || xs[0] != defaults[0] {
		t.Fatal(xs, e)
	}
	for range 3 {
		m, e := r.coins([]string{"bitcoin"})
		q := m["bitcoin"]
		if e != nil || q.Value != 44519 || q.Cap != 12345 || *q.Change != -2.1 {
			t.Fatal(q, e)
		}
	}
}
func TestDisplay(t *testing.T) {
	a := sample()
	if a.title() != "Ticker" {
		t.Fatal(a.title())
	}
	cn := asset{ID: "stock:sh600519", Exchange: "sh", Symbol: "600519", Name: "贵州茅台"}
	if !strings.HasPrefix(cn.title(false), "Gui") || cn.title(true) != cn.Name {
		t.Fatal(cn.title(false))
	}
	for _, q := range []string{"USD/CNY", "usdcny", "USD-CNY", "美元兑人民币", "yuan", "人民币"} {
		rows := search(forex, q, "fx", true)
		if len(rows) == 0 || rows[0].ID != "fx:USD/CNY" {
			t.Fatal(q)
		}
	}
}

func TestDailyHistory(t *testing.T) {
	prior := client.Transport
	defer func() { client.Transport = prior }()
	client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/api/v3/coins/bitcoin/market_chart" || req.URL.Query().Get("days") != "1" || req.URL.Query().Get("vs_currency") != "usd" || req.Header.Get("x-cg-demo-api-key") != "test" {
			t.Fatal(req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"prices":[[1710000000123,62423.1],[1710000300123,62380]]}`))}, nil
	})
	r := &ring{keys: []account{{"Demo", "test"}}}
	pts, err := r.dailyHistory("bitcoin")
	if err != nil || len(pts) != 2 || pts[0] != (point{1710000000, 62423.1}) || pts[1].Time != 1710000300 {
		t.Fatal(pts, err)
	}
}

func TestWeeklyCoinSync(t *testing.T) {
	a := newApp()
	a.cache = t.TempDir() + "/"
	a.keys.keys = []account{{"Demo", "test"}}
	a.busy["names"] = true
	now := time.Now().Truncate(time.Second)
	since := now.Add(-6 * 24 * time.Hour)
	if err := save(a.cache+"coins", defaults); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(a.cache+"coins", since, since); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"volume", "market", "symbol"} {
		a.cfg.Order = mode
		if mode != "symbol" {
			rank := ranks{Started: since.Unix(), Values: map[string]int{"bitcoin": 1}, Complete: true}
			if err := save(a.cache+mode, rank); err != nil {
				t.Fatal(err)
			}
		}
		a.sync(false)
		if mode != "symbol" && (!a.rank.Complete || a.rank.expired()) {
			t.Fatal(mode, a.rank)
		}
		if !a.nextCatalogSync.Equal(now.Add(24 * time.Hour)) {
			t.Fatal(mode, a.nextCatalogSync)
		}
	}
	old := ranks{Started: now.Add(-7 * 24 * time.Hour).Unix()}
	if !old.expired() {
		t.Fatal("ranking still fresh after seven days")
	}
}
