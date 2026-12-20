package main

import (
	"encoding/base64"
	"fmt"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func sample() *app {
	a := newApp()
	a.dir = ""
	a.index = map[string]asset{}
	for _, x := range defaults {
		a.index[x.ID] = x
	}
	a.prices["bitcoin"] = quote{Value: 44519, Change: ptr(-2.8)}
	a.prices["ethereum"] = quote{Value: 1441, Change: ptr(0.7)}
	return a
}
func ptr(f float64) *float64 { return &f }
func TestRanking(t *testing.T) {
	li := asset{ID: "stock:hk02015", Symbol: "02015", Name: "理想汽车", Exchange: "hk", Alias: "LI AUTO-W"}
	xs := []asset{forex[0], defaults[0], li, defaults[1]}
	order(xs, "market", ranks{}, map[string]quote{"bitcoin": {Cap: 200}, li.ID: {Cap: 780}, "ethereum": {Cap: 90}}, map[string]float64{"HKD": 7.8}, false)
	if xs[1] != li || xs[3] != forex[0] || li.label(false) != "LI" {
		t.Fatal(xs)
	}
	order(xs, "volume", ranks{Values: map[string]int{"ethereum": 1, "bitcoin": 2}}, nil, nil, true)
	if xs[0] != defaults[1] || xs[3] != forex[0] {
		t.Fatal(xs)
	}
	if defaults[0].barLabel(false, "initial") != "B" || defaults[1].barLabel(false, "short") != "Ξ" {
		t.Fatal()
	}
}
func TestSearch(t *testing.T) {
	xs := []asset{{Symbol: "other", Name: "Pendle"}, {Symbol: "mpendle"}, {Symbol: "pendle"}}
	if search(xs, "PENDLE", "all", false)[0] != xs[2] || len(search(forex, "usdcny", "fx", true)) != 1 || len(forex) != 23 {
		t.Fatal()
	}
	if remoteQuery("usd/cny", "all", false) != "" || remoteQuery("apple", "crypto", false) != "" {
		t.Fatal()
	}
}
func TestSwiftImport(t *testing.T) {
	raw := "{\"menu\":[\"bitcoin\",\"fx:USD/CNY\"],\"bar\":[\"bitcoin\"],\"seconds\":60,\"customOrder\":true}"
	b := []byte("<plist><dict><key>choices</key><data>" + base64.StdEncoding.EncodeToString([]byte(raw)) + "</data><key>tickerLanguage</key><string>en</string></dict></plist>")
	c, e := decodePrefs(b)
	if e != nil || c.Mode != "manual" || c.Seconds != 60 || c.Language != "en" || len(c.Menu) != 2 {
		t.Fatal(c, e)
	}
	c.selectAsset(defaults[0])
	if len(c.Bar) != 0 {
		t.Fatal(c)
	}
	path := t.TempDir() + "/prefs"
	if save(path, c) != nil || !read(path, &c) || len(c.Menu) != 1 {
		t.Fatal()
	}
}
func TestQuotes(t *testing.T) {
	k := &ring{keys: []account{{"Demo", "one"}, {"Demo", "two"}, {"Pro", "three"}}}
	for _, v := range []string{"one", "two", "three", "one"} {
		if k.next().Key != v {
			t.Fatal()
		}
	}
	xs := hints([]byte("v_hint=\"us~brk.b.n~BRK~x~GP^hk~02015~LI~x~GP^sh~123~index~x~ZS\";"))
	if len(xs) != 2 || xs[0].ID != "stock:usBRK.B" || xs[0].Exchange != "nyse" {
		t.Fatal(xs)
	}
	f := make([]string, 47)
	f[3] = "130"
	f[32] = "2.5"
	f[45] = "78"
	f[46] = "NVIDIA"
	q := parseStocks([]byte("v_usNVDA=\"" + strings.Join(f, "~") + "\";"))["stock:usNVDA"]
	if q.Cap != 78e8 || q.English != "NVIDIA" || *q.Change != 2.5 {
		t.Fatal(q)
	}
	s := snapshot{Rates: map[string]float64{"EUR": 0.8, "CNY": 7.2}}
	if s.rate("fx:EUR/CNY") != 9 || s.rate("fx:USD/CNY") != 7.2 {
		t.Fatal()
	}
}
func TestMenuEdges(t *testing.T) {
	r := mygo.Rectangle{X: -120, Y: 4, Width: 100, Height: 22}
	d := mygo.Display{Bounds: mygo.Rectangle{X: -1440, Width: 1440, Height: 960}, WorkArea: mygo.Rectangle{X: -1440, Y: 32, Width: 1440, Height: 900}}
	for _, y := range []int{0, 1, 18, 29, 31, 32} {
		if !inBar(mygo.Point{X: -60, Y: y}, r, d) {
			t.Fatal(y)
		}
	}
	if inBar(mygo.Point{X: -10, Y: 16}, r, d) || inBar(mygo.Point{X: -60, Y: 36}, r, d) {
		t.Fatal()
	}
	b := panelRect(r, d.WorkArea, 100)
	if b.X+b.Width > 0 || b.Height != 132+16*28 {
		t.Fatal(b)
	}
}
func shot(u *ui.Tester, name string) {
	if dir := os.Getenv("TICKER_TEST_IMAGES"); dir != "" {
		f, e := os.Create(dir + "/" + name + ".png")
		if e == nil {
			defer f.Close()
			png.Encode(f, u.Image())
		}
	}
}
func TestPanel(t *testing.T) {
	a := sample()
	a.keys.keys = []account{{"Demo", "test-only-key"}}
	u := ui.NewTester(a.panel, 474, 188)
	defer u.Close()
	shot(u, "panel")
	if err := u.Click("Ethereum"); err != nil || !slices.Contains(a.cfg.Bar, "ethereum") {
		t.Fatal(err, u.Texts(), a.cfg)
	}
	p, _ := u.Find("Bitcoin")
	q, _ := u.Find("Ethereum")
	u.Drag(ui.Point{X: p.X + 6, Y: p.Y + 5}, ui.Point{X: q.X + 6, Y: q.Y + 6})
	if a.cfg.Menu[0] != "ethereum" || a.title() != "Ξ 1,441   ₿ 44,519" {
		t.Fatal(a.cfg, a.title())
	}
	if err := u.RightClick("Bitcoin"); err != nil {
		t.Fatal(err)
	}
	if err := u.ChooseMenuItem("Remove from watchlist"); err != nil || len(a.cfg.Bar) != 1 {
		t.Fatal(err, u.Texts(), a.cfg)
	}
}
func TestSettings(t *testing.T) {
	a := sample()
	a.rows.Set(slices.Concat(defaults, forex))
	a.keys.keys = []account{{"Demo", "test-only-key"}}
	u := ui.NewTester(a.preferences, 740, 680)
	defer u.Close()
	shot(u, "settings")
	if err := u.Click("Bitcoin"); err != nil || slices.Contains(a.cfg.Menu, "bitcoin") {
		t.Fatal(err, u.Texts(), a.cfg)
	}
	r, _ := u.Find("Ethereum")
	u.ClickAt(ui.Point{X: 648, Y: r.Y + 6})
	if slices.Contains(a.cfg.Menu, "ethereum") {
		t.Fatal("checkbox did not remove Ethereum", a.cfg)
	}
	if a.debounce != nil {
		a.debounce.Stop()
	}
	if err := u.Click("Bold"); err != nil || !a.cfg.Appearance.Bold {
		t.Fatal(err, a.cfg)
	}
	a.cfg.Language = "zh-Hans"
	a.lang.Set("zh-Hans")
	u.Frame()
	if !u.HasText("加粗") {
		t.Fatal(u.Texts())
	}
}
func TestLive(t *testing.T) {
	if os.Getenv("TICKER_LIVE") != "1" {
		t.Skip()
	}
	t.Run("fx", func(t *testing.T) {
		c := fxCache{}
		m, e := c.quotes([]string{"fx:USD/CNY"})
		if e != nil || m["fx:USD/CNY"].Value <= 0 {
			t.Fatal(e)
		}
		t.Log(m)
	})
	t.Run("stocks", func(t *testing.T) {
		xs, e := lookup("nvda", "us")
		if e != nil || len(xs) == 0 {
			t.Fatal(e)
		}
		m, e := stockQuotes([]string{"stock:usNVDA", "stock:hk02015", "stock:sh600519"})
		if e != nil || len(m) != 3 {
			t.Fatal(m, e)
		}
	})
}
func BenchmarkSearch(b *testing.B) {
	var xs []asset
	for i := 0; i < 22000; i++ {
		xs = append(xs, asset{Symbol: fmt.Sprint(i), Name: "Coin"})
	}
	b.ResetTimer()
	for b.Loop() {
		search(xs, "211", "all", false)
	}
}

func TestLargeCatalog(t *testing.T) {
	a := sample()
	xs := make([]asset, 21000)
	for i := range xs {
		xs[i] = asset{ID: fmt.Sprint(i), Name: "Test", Symbol: fmt.Sprint(i)}
	}
	a.rows.Set(xs)
	u := ui.NewTester(a.preferences, 740, 680)
	defer u.Close()
	if len(u.Texts()) > 200 {
		t.Fatal("results should be virtualized")
	}
	if e := u.Click("Search symbols, names, IDs or currency pairs"); e != nil {
		t.Fatal(e)
	}
	u.Type("pendle")
	if a.query.Peek() != "pendle" {
		t.Fatal(a.query.Peek())
	}
}

func TestAutomaticUpgradeOnce(t *testing.T) {
	path := t.TempDir() + "/settings.json"
	old := initial()
	old.Language = "zh-Hans"
	old.Menu = []string{"ethereum", "bitcoin"}
	old.Mode = "manual"
	got, first := loadPreferences(path, func() (config, error) { return old, nil })
	if first || got.Language != old.Language || !slices.Equal(got.Menu, old.Menu) {
		t.Fatal(got)
	}
	got.Seconds = 60
	if e := save(path, got); e != nil {
		t.Fatal(e)
	}
	got, first = loadPreferences(path, func() (config, error) { t.Fatal("repeated migration"); return old, nil })
	if first || got.Seconds != 60 {
		t.Fatal(got)
	}
}
