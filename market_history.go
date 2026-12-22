package main

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func (x asset) chartSource() string {
	switch x.kind() {
	case "crypto":
		return "CoinGecko"
	case "hk", "cn":
		return "Tencent"
	default:
		return "Yahoo"
	}
}

func (x asset) marketHistory() ([]point, error) {
	if x.chartSource() == "Tencent" {
		code := x.Exchange + x.Symbol
		b, err := tencent("https://web.ifzq.gtimg.cn/appstock/app/day/query?code=" + url.QueryEscape(code))
		if err != nil {
			return nil, err
		}
		return parseTencentDay(b, code, time.Now().Unix())
	}
	symbol := strings.ReplaceAll(x.Symbol, ".", "-")
	if x.kind() == "fx" {
		symbol = strings.ReplaceAll(x.Symbol, "/", "") + "=X"
	}
	req, err := http.NewRequest("GET", "https://query1.finance.yahoo.com/v8/finance/chart/"+url.PathEscape(symbol)+"?interval=5m&range=5d", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Ticker (macOS; +https://github.com/paco0x/ticker)")
	b, err := download(req)
	if err != nil {
		return nil, err
	}
	return parseYahooDay(b, symbol, x.kind() == "fx", time.Now().Unix())
}

var noChart = errors.New("missing intraday series")

func parseTencentDay(b []byte, code string, now int64) ([]point, error) {
	var result struct {
		Data map[string]struct {
			Data []struct {
				Date string
				Data []string
			}
		}
	}
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	days := result.Data[code].Data
	var pts []point
	zone := time.FixedZone("CST", 8*3600)
	for _, day := range days {
		for _, row := range day.Data {
			fields := strings.Fields(row)
			if len(fields) < 2 {
				continue
			}
			stamp, err := time.ParseInLocation("200601021504", day.Date+fields[0], zone)
			if err != nil {
				continue
			}
			v, err := strconv.ParseFloat(fields[1], 64)
			if err == nil && v > 0 && !math.IsInf(v, 0) && stamp.Unix() <= now {
				pts = append(pts, point{stamp.Unix(), v})
			}
		}
	}
	return latestSession(pts, now)
}

func parseYahooDay(b []byte, symbol string, fx bool, now int64) ([]point, error) {
	var response struct {
		Chart struct {
			Result []struct {
				Meta       struct{ Symbol string }
				Timestamp  []int64
				Indicators struct{ Quote []struct{ Close []*float64 } }
			}
		}
	}
	if err := json.Unmarshal(b, &response); err != nil {
		return nil, err
	}
	if len(response.Chart.Result) != 1 {
		return nil, noChart
	}
	result := response.Chart.Result[0]
	if result.Meta.Symbol != symbol || len(result.Indicators.Quote) == 0 {
		return nil, noChart
	}
	closes := result.Indicators.Quote[0].Close
	var pts []point
	for i, stamp := range result.Timestamp {
		if i < len(closes) && closes[i] != nil && *closes[i] > 0 && stamp <= now {
			pts = append(pts, point{stamp, *closes[i]})
		}
	}
	if fx {
		return mergePoints(nil, pts, now), nil
	}
	return latestSession(pts, now)
}

// The regular sessions of the supported stock exchanges each fit within
// one UTC date. Use the latest session even on weekends and holidays.
func latestSession(pts []point, now int64) ([]point, error) {
	var last int64
	for _, p := range pts {
		last = max(last, p.Time)
	}
	if last == 0 || last < now-14*daySeconds {
		return nil, noChart
	}
	start := last / daySeconds * daySeconds
	return mergePoints(nil, pts, start+daySeconds-1), nil
}
