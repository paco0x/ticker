package main

import (
	"cmp"
	"fmt"
	"github.com/mozillazg/go-pinyin"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"math"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

type asset struct{ ID, Symbol, Name, Exchange, Alias string }
type quote struct {
	Value, Cap     float64
	Change         *float64
	Stamp, English string
}
type account struct{ Plan, Key string }
type appearance struct {
	Style string
	Size  int
	Bold  bool
}
type config struct {
	TrayLayout            string
	AboveTaskbar          bool
	DisableUpdates        bool
	ShowTypeColumn        bool
	TranslucentPanel      bool
	PanelTransparency     int
	GreenUp               bool
	Menu, Bar             []string
	Stocks                map[string]asset
	Seconds               int
	Order, Mode, Language string
	Appearance            appearance
}

var intervals = []int{30, 60, 120, 300, 600, 900, 1800, 3600}
var defaults = []asset{{ID: "bitcoin", Symbol: "btc", Name: "Bitcoin"}, {ID: "ethereum", Symbol: "eth", Name: "Ethereum"}}

const defaultPanelTransparency = 30

func initial() config {
	c := config{PanelTransparency: defaultPanelTransparency, Menu: []string{"bitcoin", "ethereum"}, Bar: []string{"bitcoin"}, Stocks: map[string]asset{}, Seconds: 300, Order: "market", Mode: "follow", Language: "system", Appearance: appearance{"short", 11, false}}
	if runtime.GOOS == "windows" {
		c.TrayLayout = "single"
		c.Appearance = appearance{Style: "ticker", Size: 12}
	}
	return c
}
func (c *config) normalize() {
	if c.Stocks == nil {
		c.Stocks = map[string]asset{}
	}
	if !slices.Contains(intervals, c.Seconds) {
		c.Seconds = 300
	}
	c.PanelTransparency = max(0, min(100, c.PanelTransparency))
	c.Appearance.Size = max(10, min(14, c.Appearance.Size))
	seen := map[string]bool{}
	c.Menu = slices.DeleteFunc(c.Menu, func(id string) bool {
		if seen[id] || id == "" {
			return true
		}
		seen[id] = true
		return false
	})
	c.Bar = slices.DeleteFunc(c.Bar, func(id string) bool { return !seen[id] })
}
func toggle(ids []string, id string) []string {
	if slices.Contains(ids, id) {
		return slices.DeleteFunc(ids, func(s string) bool { return s == id })
	}
	return append(ids, id)
}
func (c *config) selectAsset(x asset) {
	c.Menu = toggle(c.Menu, x.ID)
	if !slices.Contains(c.Menu, x.ID) {
		delete(c.Stocks, x.ID)
		c.Bar = slices.DeleteFunc(c.Bar, func(id string) bool { return id == x.ID })
	} else if x.Exchange != "" {
		c.Stocks[x.ID] = x
	}
}
func (x asset) kind() string {
	if strings.HasPrefix(x.ID, "fx:") {
		return "fx"
	}
	switch x.Exchange {
	case "":
		return "crypto"
	case "hk":
		return "hk"
	case "sh", "sz", "bj":
		return "cn"
	default:
		return "us"
	}
}
func (x asset) currency() string {
	switch x.kind() {
	case "cn":
		return "CNY"
	case "hk":
		if strings.HasPrefix(x.Symbol, "8") {
			return "CNY"
		}
		return "HKD"
	}
	return "USD"
}
func pick(zh bool, en, cn string) string {
	if zh {
		return cn
	}
	return en
}
func (x asset) title(zh bool) string {
	if x.Exchange == "hk" && zh {
		return cleanHK(x.Name)
	}
	if x.kind() == "fx" {
		return pick(zh, x.Name, x.Alias)
	}
	if x.kind() == "us" && x.Alias == "" && hasHan(x.Name) {
		return x.Symbol
	}
	if !zh && (x.kind() == "hk" || x.kind() == "cn") {
		if x.Exchange == "hk" {
			if name := x.hkEnglish(); name != "" {
				return name
			}
		}
		if hasHan(x.Name) {
			words := pinyin.LazyPinyin(x.Name, pinyin.NewArgs())
			for i, w := range words {
				if w != "" {
					words[i] = strings.ToUpper(w[:1]) + w[1:]
				}
			}
			if len(words) > 0 {
				return strings.Join(words, " ")
			}
		}
	}
	return x.Name
}
func hasHan(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r >= 0x3400 && r <= 0x9fff }) >= 0
}

// Search hints can append a lowercase listing marker to a Chinese name.
// Quote abbreviations use a hyphen before the marker.
var hkMarker = regexp.MustCompile("(?i)(-[SWBR]+|([一-龥]) *[wsbr]+)$")

func cleanHK(name string) string {
	name = strings.TrimSpace(name)
	if cleaned := hkMarker.ReplaceAllString(name, "$2"); cleaned != "" {
		return cleaned
	}
	return name
}
func (x asset) hkEnglish() string {
	name := cleanHK(x.Alias)
	if name == x.Symbol || name == "-" || hasHan(name) {
		return ""
	}
	parts := strings.Fields(name)
	for i, w := range parts {
		if (len(w) > 4 || i > 0 && len(w) == 4 || len(parts) > 1 && len(w) == 2) && w == strings.ToUpper(w) {
			parts[i] = w[:1] + strings.ToLower(w[1:])
		}
	}
	return strings.Join(parts, " ")
}
func (x asset) label(zh bool) string {
	if x.kind() == "hk" {
		if english := x.hkEnglish(); english != "" {
			first, _, _ := strings.Cut(english, " ")
			if len(first) <= 4 {
				return strings.ToUpper(first)
			}
			return first
		}
		if n := []rune(x.title(zh)); len(n) > 0 {
			return string(n[:min(len(n), 4)])
		}
	}
	return strings.ToUpper(x.Symbol)
}
func (x asset) barLabel(zh bool, style string) string {
	name := x.label(zh)
	if style == "ticker" || x.kind() != "crypto" {
		return name
	}
	if style == "short" {
		switch x.ID {
		case "bitcoin":
			return "₿"
		case "ethereum":
			return "Ξ"
		}
	}
	for _, r := range name {
		return string(r)
	}
	return name
}

var numbers = message.NewPrinter(language.English)

func (x asset) price(v float64, bar bool) string {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	if metalSymbol(x.ID) != "" {
		return numbers.Sprintf("%.2f", v)
	}
	if x.kind() == "fx" {
		if v < 0.1 {
			return fmt.Sprintf("%.6f", v)
		}
		return fmt.Sprintf("%.4f", v)
	}
	prefix := "$"
	if x.Exchange != "" {
		if x.currency() == "CNY" {
			prefix = "¥"
		} else if x.currency() == "HKD" {
			prefix = "HK$"
		}
		t := numbers.Sprintf("%.4f", v)
		return prefix + strings.TrimSuffix(strings.TrimSuffix(t, "0"), "0")
	}
	if bar {
		prefix = ""
	}
	if v < 1e-8 {
		return prefix + fmt.Sprintf("%.2g", v)
	}
	return prefix + numbers.Sprintf("%.*f", max(0, 2-int(math.Floor(math.Log10(v)))), v)
}
func usdCap(x asset, q quote, rates map[string]float64) float64 {
	if x.kind() == "fx" {
		return 0
	}
	if x.currency() == "USD" {
		return q.Cap
	}
	if r := rates[x.currency()]; r > 0 {
		return q.Cap / r
	}
	return 0
}

type ranks struct {
	Values   map[string]int
	Started  int64
	Page     int
	Complete bool
}

func order(items []asset, mode string, ranking ranks, prices map[string]quote, rates map[string]float64, zh bool) {
	if mode == "manual" {
		return
	}
	key := func(x asset) float64 {
		if mode == "market" {
			if c := usdCap(x, prices[x.ID], rates); c > 0 {
				return c
			}
		}
		if n := ranking.Values[x.ID]; n > 0 {
			return -float64(n)
		}
		return -math.MaxFloat64
	}
	slices.SortStableFunc(items, func(x, y asset) int {
		if x.kind() == "fx" {
			if y.kind() == "fx" {
				return 0
			}
			return 1
		}
		if y.kind() == "fx" {
			return -1
		}
		if mode == "symbol" {
			if d := cmp.Compare(x.label(zh), y.label(zh)); d != 0 {
				return d
			}
			return cmp.Compare(x.ID, y.ID)
		}
		return cmp.Compare(key(y), key(x))
	})
}
func compact(s string) string {
	return strings.NewReplacer("/", "", "-", "", " ", "").Replace(strings.ToLower(s))
}
func search(input []asset, term, src string, zh bool) []asset {
	term = strings.ToLower(strings.TrimSpace(term))
	var bins [4][]asset
	for _, x := range input {
		if src != "all" && x.kind() != src {
			continue
		}
		i := 0
		if term != "" {
			t, l := strings.ToLower(x.Symbol), strings.ToLower(x.label(zh))
			switch {
			case t == term || l == term || x.kind() == "fx" && compact(t) == compact(term):
			case strings.HasPrefix(t, term) || strings.HasPrefix(l, term):
				i = 1
			case strings.Contains(t, term) || strings.Contains(l, term):
				i = 2
			case strings.Contains(strings.ToLower(x.Name+" "+x.ID+" "+x.Alias), term) || x.Exchange != "" && strings.Contains(strings.ToLower(x.title(zh)), term):
				i = 3
			default:
				continue
			}
		}
		bins[i] = append(bins[i], x)
	}
	return slices.Concat(bins[:]...)
}
func remoteQuery(term, src string, selected bool) string {
	term = strings.ToLower(strings.TrimSpace(term))
	if selected || src == "fx" || src == "crypto" || term == "" || len([]rune(term)) > 40 {
		return ""
	}
	if src == "all" {
		for _, x := range forex {
			if compact(term) == compact(x.Symbol) || term == x.Alias {
				return ""
			}
		}
	}
	return term
}
