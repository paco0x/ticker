package main

import (
	"github.com/egoist/mygo/ui"
	"os"
	"strings"
	"testing"
)

func TestHongKongRows(t *testing.T) {
	a := sample()
	a.cfg.Menu = nil
	a.issuers = map[string]issuer{"stock:hk01810": {Name: "Xiaomi Corporation"}, "stock:hk02015": {Name: "Li Auto Inc."}}
	for _, tc := range []struct{ code, cn, en, label, detail string }{
		{"01810", "小米集团w", "XIAOMI-W", "Xiaomi", "Xiaomi Corporation"},
		{"02015", "理想汽车 w", "LI AUTO-W", "LI", "Li Auto Inc."},
		{"00005", "汇丰控股", "HSBC HOLDINGS", "HSBC", "HSBC Holdings"},
		{"99901", "示例集团", "EXAMPLE GROUP-SW", "Example", "Example Group"},
	} {
		id := "stock:hk" + tc.code
		x := asset{ID: id, Exchange: "hk", Name: tc.cn, Symbol: tc.code}
		a.cfg.selectAsset(x)
		fields := make([]string, 47)
		fields[3] = "24.22"
		fields[45] = "6234.5093"
		fields[46] = tc.en
		q := parseStocks([]byte("v_hk" + tc.code + "=\"" + strings.Join(fields, "~") + "\";"))[id]
		a.prices[id] = q
		x = a.named(x)
		if x.label(false) != tc.label || a.detail(x) != tc.detail || x.title(true) != cleanHK(tc.cn) {
			t.Fatal(x, x.label(false), a.detail(x), x.title(true))
		}
		if len(search([]asset{x}, tc.code, "hk", false)) != 1 {
			t.Fatal("code lookup lost")
		}
	}
	u := ui.NewTester(a.panel, panelWidth, float32(a.panelHeight()))
	defer u.Close()
	if !u.HasText("Xiaomi Corporation") || !u.HasText("Li Auto Inc.") {
		t.Fatal(u.Texts())
	}
	for _, v := range u.Texts() {
		if strings.Contains(v, "01810") || strings.Contains(v, "02015") {
			t.Fatal(v)
		}
	}
	shot(u, "hong-kong")
}
func TestHKMissingMetadata(t *testing.T) {
	x := asset{Symbol: "12345", Exchange: "hk", Name: "测试", Alias: "TEST"}
	if sample().detail(x) != "TEST" || x.title(true) != "测试" {
		t.Fatal(x)
	}
}
func TestLiveHK(t *testing.T) {
	if os.Getenv("TICKER_LIVE") != "1" {
		t.Skip()
	}
	if n, e := issuerName("01810"); e != nil || n != "Xiaomi Corporation" {
		t.Fatal(n, e)
	}
	for _, term := range []string{"li", "xiaomi"} {
		xs, e := lookup(term, "hk")
		if e != nil {
			t.Fatal(e)
		}
		rows := search(xs, term, "hk", false)
		if len(rows) == 0 || !strings.EqualFold(rows[0].label(false), term) {
			t.Fatal(term, rows)
		}
	}
}
