package main

import (
	"context"
	"net"
	"net/url"
	"strings"
	"testing"
)

func TestQuoteWarnings(t *testing.T) {
	a := newApp()
	a.cfg.Menu = []string{"bitcoin", "ethereum", "fx:USD/CNY"}
	a.keys.keys = []account{{}}
	a.reindex()
	a.recordResult("crypto", a.cfg.Menu[:2], map[string]quote{"bitcoin": {}}, nil, "22:04:11")
	a.recordResult("fx", a.cfg.Menu[2:], nil, &url.Error{URL: "sensitive", Err: &net.DNSError{IsTimeout: true}}, "22:04:12")
	msg := a.warning()
	for _, want := range []string{"CoinGecko", "ETH", "Missing quotes", "fxapi.app", "DNS timeout", "22:04:12"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("%s missing from %s", want, msg)
		}
	}
	if strings.Contains(msg, "BTC") || strings.Contains(msg, "sensitive") {
		t.Fatal(msg)
	}
	a.recordResult("crypto", a.cfg.Menu[:2], map[string]quote{"bitcoin": {}, "ethereum": {}}, nil, "")
	a.cfg.Language = "zh-Hans"
	if strings.Contains(a.warning(), "CoinGecko") || !strings.Contains(a.warning(), "DNS 解析超时") {
		t.Fatal(a.warning())
	}
	a.recordResult("fx", a.cfg.Menu[2:], map[string]quote{"fx:USD/CNY": {}}, nil, "")
	if a.warning() != "" {
		t.Fatal(a.warning())
	}
	if a.reason(httpFailure{"host", 429}) != "HTTP 429 请求过于频繁" || a.reason(context.DeadlineExceeded) != "请求超时" {
		t.Fatal("wrong category")
	}
}

func TestRefreshStatus(t *testing.T) {
	a := newApp()
	a.last = "22:04:00"
	a.busy["names"] = false
	a.busy["update"] = true
	a.busy["crypto"] = true
	a.busy["fx"] = true
	delete(a.busy, "crypto")
	if a.refreshStatus() != "Refreshing…" {
		t.Fatal(a.refreshStatus())
	}
	delete(a.busy, "fx")
	if a.refreshStatus() != a.last {
		t.Fatal(a.refreshStatus())
	}
}
