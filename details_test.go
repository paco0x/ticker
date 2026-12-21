package main

import "testing"

func TestDetailURL(t *testing.T) {
	const tv = "https://www.tradingview.com/symbols/"
	for _, tc := range []struct {
		x    asset
		want string
	}{
		{defaults[0], "https://www.coingecko.com/en/coins/bitcoin"},
		{asset{ID: "wrapped-bitcoin", Symbol: "wbtc"}, "https://www.coingecko.com/en/coins/wrapped-bitcoin"},
		{forex[0], tv + "USDCNY/"},
		{asset{Exchange: "nasdaq", Symbol: "aapl"}, tv + "NASDAQ-AAPL/"},
		{asset{Exchange: "nyse", Symbol: "BRK.B"}, tv + "NYSE-BRK.B/"},
		{asset{Exchange: "us", Symbol: "SPY"}, "https://www.tradingview.com/chart/?symbol=SPY"},
		{asset{Exchange: "hk", Symbol: "00700"}, tv + "HKEX-700/"},
		{asset{Exchange: "sh", Symbol: "600519"}, tv + "SSE-600519/"},
		{asset{Exchange: "sz", Symbol: "000001"}, tv + "SZSE-000001/"},
		{asset{Exchange: "bj", Symbol: "920799"}, "https://quote.eastmoney.com/bj/920799.html"},
		{asset{ID: "stock:usAAPL"}, ""},
		{asset{Exchange: "us", Symbol: "../bad"}, ""},
	} {
		if got := tc.x.detailURL(); got != tc.want {
			t.Errorf("%+v: got %q, want %q", tc.x, got, tc.want)
		}
	}
}
