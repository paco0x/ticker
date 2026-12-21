package main

import (
	"net/url"
	"strings"
)

func (x asset) detailURL() string {
	symbol := strings.ToUpper(x.Symbol)
	switch x.kind() {
	case "crypto":
		if x.ID == "" || x.ID == "." || x.ID == ".." || strings.HasPrefix(x.ID, "stock:") {
			return ""
		}
		return "https://www.coingecko.com/en/coins/" + url.PathEscape(x.ID)
	case "fx":
		symbol = strings.ReplaceAll(strings.TrimPrefix(x.ID, "fx:"), "/", "")
	case "hk":
		symbol = strings.TrimLeft(symbol, "0")
	}
	if !validSymbol.MatchString(symbol) {
		return ""
	}
	var exchange string
	switch x.Exchange {
	case "nasdaq":
		exchange = "NASDAQ-"
	case "nyse":
		exchange = "NYSE-"
	case "hk":
		exchange = "HKEX-"
	case "sh":
		exchange = "SSE-"
	case "sz":
		exchange = "SZSE-"
	case "bj":
		// TradingView has no verified Beijing exchange prefix.
		return "https://quote.eastmoney.com/bj/" + symbol + ".html"
	case "us":
		// Let TradingView resolve US symbols without a known exchange.
		return "https://www.tradingview.com/chart/?symbol=" + url.QueryEscape(symbol)
	}
	return "https://www.tradingview.com/symbols/" + exchange + symbol + "/"
}
