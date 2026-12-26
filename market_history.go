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
	if metalSymbol(x.ID) != "" {
		return "Sina"
	}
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
	if symbol := metalSymbol(x.ID); symbol != "" {
		b, err := fetch("https://stock2.finance.sina.com.cn/futures/api/json.php/GlobalFuturesService.getGlobalFuturesMinLine?symbol="+symbol, account{})
		if err != nil {
			return nil, err
		}
		return parseMetalSession(b, time.Now().Unix())
	}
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

var beijingTime = time.FixedZone("UTC+8", 8*3600)

// Sina's London metal CFD session spans midnight in Beijing. The opening
// row has four extra fields. Read the trade price, not the running average.
func parseMetalSession(b []byte, now int64) ([]point, error) {
	var data struct {
		Rows [][]string `json:"minLine_1d"`
	}
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, err
	}
	var pts []point
	var last int64
	for _, row := range data.Rows {
		if len(row) != 6 && len(row) != 10 {
			continue
		}
		row = row[len(row)-6:]
		stamp, err := time.ParseInLocation(time.DateTime, row[5], beijingTime)
		if err != nil || stamp.Unix() > now || stamp.Format("15:04") != row[0] {
			continue
		}
		v, err := strconv.ParseFloat(row[1], 64)
		if err != nil || !(v > 0) || math.IsInf(v, 0) {
			continue
		}
		last = max(last, stamp.Unix())
		pts = append(pts, point{stamp.Unix(), v})
	}
	// Retain the last trading session over weekends and holidays.
	pts = mergePoints(nil, pts, last)
	if last < now-5*daySeconds || !drawable(pts) {
		return nil, noChart
	}
	return pts, nil
}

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
