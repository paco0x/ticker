package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

type issuer struct {
	Name       string
	RetryAfter time.Time
}

// Yahoo uses at least four digits for HK listings, while the quote feed uses five.
func issuerName(code string) (string, error) {
	n, e := strconv.Atoi(code)
	if e != nil || n <= 0 || n > 99999 {
		return "", fmt.Errorf("invalid HK symbol")
	}
	symbol := fmt.Sprintf("%04d.HK", n)
	req, e := http.NewRequest("GET", "https://query1.finance.yahoo.com/v8/finance/chart/"+symbol+"?interval=1d&range=1d", nil)
	if e != nil {
		return "", e
	}
	req.Header.Set("User-Agent", "Ticker (macOS; +https://github.com/paco0x/ticker)")
	data, e := download(req)
	if e != nil {
		return "", e
	}
	var v struct {
		Chart struct {
			Result []struct {
				Meta struct{ Symbol, LongName string }
			}
		}
	}
	if json.Unmarshal(data, &v) != nil || len(v.Chart.Result) != 1 {
		return "", fmt.Errorf("missing issuer metadata")
	}
	m := v.Chart.Result[0].Meta
	name := strings.TrimSpace(m.LongName)
	if m.Symbol != symbol || name == "" || name == symbol || name == code {
		return "", fmt.Errorf("missing issuer name")
	}
	return name, nil
}

// One request at a time, independent of prices. Keep stale names on failure.
func (a *app) refreshIssuers() {
	if a.busy["issuers"] || a.cache == "" || a.zh() {
		return
	}
	for _, id := range a.cfg.Menu {
		x := a.cfg.Stocks[id]
		if x.Exchange != "hk" || time.Now().Before(a.issuers[id].RetryAfter) {
			continue
		}
		a.busy["issuers"] = true
		go func() {
			name, err := issuerName(x.Symbol)
			mygo.RunOnMain(func() {
				delete(a.busy, "issuers")
				record := a.issuers[id]
				if err == nil {
					record = issuer{Name: name, RetryAfter: time.Now().Add(7 * 24 * time.Hour)}
				} else {
					record.RetryAfter = time.Now().Add(6 * time.Hour)
				}
				if a.issuers == nil {
					a.issuers = map[string]issuer{}
				}
				a.issuers[id] = record
				save(a.cache+"issuers", a.issuers)
				if err == nil {
					a.paint()
				}
				a.refreshIssuers()
			})
		}()
		return
	}
}

func (a *app) detail(x asset) string {
	if x.Exchange == "hk" && !a.zh() {
		if name := a.issuers[x.ID].Name; name != "" {
			return name
		}
	}
	return x.title(a.zh())
}
