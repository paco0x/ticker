package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/text/encoding/simplifiedchinese"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

var client = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func fetch(addr string, k account) ([]byte, error) {
	req, e := http.NewRequest("GET", addr, nil)
	if e != nil {
		return nil, e
	}
	if k.Key != "" {
		req.Header.Set("x-cg-"+strings.ToLower(k.Plan)+"-api-key", k.Key)
	}
	return download(req)
}

type httpFailure struct {
	host string
	code int
}

func (e httpFailure) Error() string { return fmt.Sprintf("%s: HTTP %d", e.host, e.code) }
func download(req *http.Request) ([]byte, error) {
	// Client.Timeout can mask an outstanding resolver call with a generic deadline error.
	var resolving atomic.Bool
	trace := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) { resolving.Store(true) },
		DNSDone:  func(httptrace.DNSDoneInfo) { resolving.Store(false) },
		GotConn:  func(httptrace.GotConnInfo) { resolving.Store(false) },
	}
	resp, e := client.Do(req.WithContext(httptrace.WithClientTrace(req.Context(), trace)))
	if e != nil {
		if resolving.Load() && errors.Is(e, context.DeadlineExceeded) {
			return nil, &net.DNSError{Name: req.URL.Hostname(), Err: "lookup timed out", IsTimeout: true}
		}
		return nil, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, httpFailure{req.URL.Host, resp.StatusCode}
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}

type ring struct {
	keys   []account
	cursor atomic.Uint64
}

func (r *ring) next() account { return r.keys[(r.cursor.Add(1)-1)%uint64(len(r.keys))] }
func (r *ring) get(path string, v any) error {
	k := r.next()
	host := "api"
	if k.Plan == "Pro" {
		host = "pro-api"
	}
	data, e := fetch("https://"+host+".coingecko.com/api/v3/"+path, k)
	if e != nil {
		return e
	}
	return json.Unmarshal(data, v)
}
func (r *ring) coins(ids []string) (map[string]quote, error) {
	var records map[string]map[string]*float64
	err := r.get("simple/price?vs_currencies=usd&include_market_cap=true&include_24hr_change=true&ids="+url.QueryEscape(strings.Join(ids, ",")), &records)
	out := map[string]quote{}
	for id, row := range records {
		if v := row["usd"]; v != nil {
			q := quote{Value: *v, Change: row["usd_24h_change"]}
			if n := row["usd_market_cap"]; n != nil {
				q.Cap = *n
			}
			out[id] = q
		}
	}
	return out, err
}
func hints(b []byte) []asset {
	var s string
	i, j := strings.IndexByte(string(b), '"'), strings.LastIndexByte(string(b), '"')
	if i < 0 || j <= i || json.Unmarshal(b[i:j+1], &s) != nil {
		return nil
	}
	var out []asset
	for _, row := range strings.Split(s, "^") {
		f := strings.Split(row, "~")
		if len(f) < 5 || f[4] != "GP" && f[4] != "GP-A" {
			continue
		}
		symbol, ex := strings.ToUpper(f[1]), f[0]
		switch ex {
		case "us":
			if i := strings.LastIndexByte(symbol, '.'); i > 0 {
				switch symbol[i:] {
				case ".OQ":
					ex = "nasdaq"
				case ".N":
					ex = "nyse"
				}
				symbol = symbol[:i]
			}
		case "hk", "sh", "sz", "bj":
		default:
			continue
		}
		if validSymbol.MatchString(symbol) {
			out = append(out, asset{ID: "stock:" + f[0] + symbol, Symbol: symbol, Exchange: ex, Name: f[2]})
		}
	}
	return out
}

var validSymbol = regexp.MustCompile("^[A-Z0-9][A-Z0-9.-]{0,14}$")
var beijing = regexp.MustCompile("^92[0-9]{4}$")

const stockURL = "https://qt.gtimg.cn/q="

func tencent(q string) ([]byte, error) {
	b, e := fetch(q, account{})
	if e == nil && !utf8.Valid(b) {
		return simplifiedchinese.GB18030.NewDecoder().Bytes(b)
	}
	return b, e
}
func lookup(term, source string) ([]asset, error) {
	get := func(market string) ([]asset, error) {
		b, e := tencent("https://smartbox.gtimg.cn/s3/?v=2&t=" + market + "&q=" + url.QueryEscape(term))
		return hints(b), e
	}
	var xs []asset
	var e error
	if source != "hk" {
		xs, e = get("all")
	}
	// The combined market search can omit HK results for short English queries.
	if source == "hk" || source == "all" && len(term) >= 2 && term[0] >= 'a' && term[0] <= 'z' {
		more, err := get("hk")
		if source == "hk" {
			e = err
		}
		xs = append(xs, more...)
	}
	if source == "all" || source == "hk" {
		seen := map[string]bool{}
		var ids []string
		for _, x := range xs {
			if x.Exchange == "hk" && !seen[x.ID] {
				ids = append(ids, x.ID)
				seen[x.ID] = true
			}
		}
		if len(ids) > 0 {
			quotes, _ := stockQuotes(ids)
			for i, x := range xs {
				if x.Exchange == "hk" {
					xs[i].Alias = quotes[x.ID].English
				}
			}
		}
	}
	if beijing.MatchString(term) {
		b, _ := tencent(stockURL + "bj" + term)
		if f := records(b)["bj"+term]; len(f) > 32 && f[2] == term {
			xs = append(xs, asset{ID: "stock:bj" + term, Symbol: term, Exchange: "bj", Name: f[1]})
		}
	}
	return xs, e
}
func records(b []byte) map[string][]string {
	m := map[string][]string{}
	for _, line := range strings.Split(string(b), ";") {
		parts := strings.Split(strings.TrimSpace(line), "\"")
		if len(parts) < 3 || !strings.HasPrefix(parts[0], "v_") || !strings.HasSuffix(parts[0], "=") {
			continue
		}
		if fields := strings.Split(parts[1], "~"); len(fields) > 32 {
			m[parts[0][2:len(parts[0])-1]] = fields
		}
	}
	return m
}
func stockQuotes(ids []string) (map[string]quote, error) {
	codes := make([]string, len(ids))
	for i, id := range ids {
		codes[i] = strings.TrimPrefix(id, "stock:")
	}
	b, e := tencent(stockURL + strings.Join(codes, ","))
	return parseStocks(b), e
}
func parseStocks(b []byte) map[string]quote {
	m := map[string]quote{}
	for code, f := range records(b) {
		v, err := strconv.ParseFloat(f[3], 64)
		if err != nil || v <= 0 {
			continue
		}
		q := quote{Value: v, Stamp: f[30]}
		if c, err := strconv.ParseFloat(f[32], 64); err == nil {
			q.Change = &c
		}
		if len(f) > 45 {
			n, _ := strconv.ParseFloat(f[45], 64)
			q.Cap = n * 1e8
		}
		if len(f) > 46 && (strings.HasPrefix(code, "us") || strings.HasPrefix(code, "hk")) {
			q.English = f[46]
		}
		m["stock:"+code] = q
	}
	return m
}
func nasdaq() (map[string]string, error) {
	names := map[string]string{}
	for file, test := range map[string]int{"nasdaqlisted": 3, "otherlisted": 6} {
		b, e := fetch("https://www.nasdaqtrader.com/dynamic/SymDir/"+file+".txt", account{})
		if e != nil {
			return nil, e
		}
		for _, row := range strings.Split(string(b), "\n") {
			f := strings.Split(row, "|")
			if len(f) <= test || f[test] != "N" {
				continue
			}
			n, _, _ := strings.Cut(f[1], " - ")
			names[strings.ReplaceAll(f[0], "/", ".")] = strings.TrimSuffix(n, " Common Stock")
		}
	}
	return names, nil
}

type snapshot struct {
	Base      string
	Timestamp time.Time
	Rates     map[string]float64
}

func (s snapshot) rate(id string) float64 {
	a, b, _ := strings.Cut(strings.TrimPrefix(id, "fx:"), "/")
	value := func(c string) float64 {
		if c == "USD" {
			return 1
		}
		return s.Rates[c]
	}
	if value(a) > 0 {
		return value(b) / value(a)
	}
	return 0
}

type fxCache struct {
	Last     snapshot
	Fetched  time.Time
	Previous map[string]float64
}

func (c *fxCache) quotes(ids []string) (map[string]quote, error) {
	if time.Since(c.Fetched) >= 5*time.Minute {
		b, e := fetch("https://fxapi.app/api/usd.json", account{})
		if e != nil {
			return nil, e
		}
		var s snapshot
		if json.Unmarshal(b, &s) != nil || s.Base != "USD" || s.Timestamp.IsZero() || s.Timestamp.Before(c.Last.Timestamp) || len(s.Rates) == 0 {
			return nil, fmt.Errorf("fxapi.app")
		}
		c.Last = s
		c.Fetched = time.Now()
	}
	m := map[string]quote{}
	for _, id := range ids {
		if v := c.Last.rate(id); v > 0 {
			m[id] = c.referenceQuote(id, v, c.Last.Timestamp)
		}
	}
	return m, nil
}

func (c *fxCache) referenceQuote(id string, v float64, stamp time.Time) quote {
	q := quote{Value: v, Stamp: stamp.Local().Format(time.DateTime)}
	day := stamp.UTC().AddDate(0, 0, -1).Format(time.DateOnly)
	if c.Previous == nil {
		c.Previous = map[string]float64{}
	}
	pair := strings.TrimPrefix(id, "fx:")
	key := strings.ToLower(pair) + "/" + day
	if c.Previous[key] == 0 {
		b, e := fetch("https://fxapi.app/api/history/"+key+".json", account{})
		var prev struct {
			Base, Target, Date string
			Rate               float64
		}
		if e == nil && json.Unmarshal(b, &prev) == nil && prev.Date == day && prev.Base+"/"+prev.Target == pair && prev.Rate > 0 {
			c.Previous[key] = prev.Rate
		}
	}
	if ref := c.Previous[key]; ref > 0 {
		d := (v/ref - 1) * 100
		q.Change = &d
	}
	return q
}
