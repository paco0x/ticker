package main

import (
	"encoding/base64"
	"fmt"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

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
	var opened []string
	a.openURL = func(link string) error { opened = append(opened, link); return nil }
	a.keys.keys = []account{{"Demo", "test-only-key"}}
	u := ui.NewTester(a.panel, panelWidth, float32(a.panelHeight()))
	defer u.Close()
	shot(u, "panel")
	if a.panelWidth() != 420 || u.HasText("Type") || u.HasText("Crypto") {
		t.Fatal(u.Texts())
	}
	if err := u.Click("Ethereum"); err != nil || !slices.Equal(opened, []string{"https://www.coingecko.com/en/coins/ethereum"}) || slices.Contains(a.cfg.Bar, "ethereum") {
		t.Fatal(err, opened, a.cfg.Bar)
	}
	if err := u.Click("Edit"); err != nil || !u.HasText("Done") || u.HasText("Price") {
		t.Fatal(err, u.Texts())
	}
	shot(u, "edit")
	box, _ := u.Find("Bitcoin")
	u.ClickAt(ui.Point{X: 24, Y: box.Y + 6})
	if len(a.cfg.Bar) != 0 {
		t.Fatal("checkbox did not unpin Bitcoin", a.cfg.Bar)
	}
	u.ClickAt(ui.Point{X: 24, Y: box.Y + 6})
	if !slices.Equal(a.cfg.Bar, []string{"bitcoin"}) {
		t.Fatal(a.cfg.Bar)
	}
	if err := u.Click("Ethereum"); err != nil || !slices.Contains(a.cfg.Bar, "ethereum") {
		t.Fatal(err, u.Texts(), a.cfg)
	}
	if u.HasText("↑") || u.HasText("↓") {
		t.Fatal(u.Texts())
	}
	grip, ok := u.Find("≡")
	if !ok {
		t.Fatal("missing drag handle")
	}
	for _, x := range []float32{box.X + 6, 24, 54, 300, grip.X + 6} {
		first, second := a.cfg.Menu[0], a.cfg.Menu[1]
		u.Drag(ui.Point{X: x, Y: box.Y + 6}, ui.Point{X: x, Y: box.Y + panelRowHeight + 6})
		if !slices.Equal(a.cfg.Menu, []string{second, first}) || !slices.Equal(a.cfg.Bar, []string{"bitcoin", "ethereum"}) {
			t.Fatalf("drag at x=%v: menu=%v pinned=%v", x, a.cfg.Menu, a.cfg.Bar)
		}
	}
	a.cfg.Appearance.Style = "short"
	if a.title() != "Ξ 1,441   ₿ 44,519" {
		t.Fatal(a.title())
	}
	if err := u.Click("Done"); err != nil || !u.HasText("Edit") || u.HasText("≡") || len(opened) != 1 {
		t.Fatal(err, u.Texts(), opened)
	}
	if err := u.RightClick("Bitcoin"); err != nil {
		t.Fatal(err)
	}
	if err := u.ChooseMenuItem("Remove from watchlist"); err != nil || len(a.cfg.Bar) != 1 || len(opened) != 1 {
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
	for _, tab := range []string{"General", "API keys", "Appearance"} {
		if err := u.Click(tab); err != nil {
			t.Fatal(err)
		}
		shot(u, tab)
	}
	if err := u.Click("Bold"); err != nil || !a.cfg.Appearance.Bold {
		t.Fatal(err, a.cfg)
	}
	if err := u.Click("Show type column"); err != nil || a.panelWidth() != 540 {
		t.Fatal(err, a.cfg)
	}
	a.cfg.Language = "zh-Hans"
	a.lang.Set("zh-Hans")
	u.Frame()
	if err := u.Click("显示类型列"); err != nil || a.panelWidth() != 420 {
		t.Fatal(err, a.cfg)
	}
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

func TestPanelAssetTypes(t *testing.T) {
	a := sample()
	a.cfg.Mode = "manual"
	a.last = "22:59:01"
	a.prices["fx:USD/CNY"] = quote{Value: 6.7046, Change: ptr(0.01)}
	a.keys.keys = []account{{"Demo", "test-only-key"}}
	a.cfg.Menu = []string{"bitcoin", "fx:USD/CNY"}
	a.reindex()
	for _, x := range []asset{
		{ID: "stock:usNVDA", Exchange: "nasdaq", Symbol: "NVDA", Name: "NVIDIA Corporation"},
		{ID: "stock:hk02015", Exchange: "hk", Symbol: "02015", Name: "理想汽车", Alias: "LI AUTO-W"},
		{ID: "stock:sh600000", Exchange: "sh", Symbol: "600000", Name: "浦发银行"},
	} {
		a.cfg.selectAsset(x)
		a.prices[x.ID] = quote{Value: 44.46, Change: ptr(0.4)}
	}
	for lang, labels := range map[string][]string{"en": {"Crypto", "US Stock", "Hong Kong Stock", "A-shares", "Forex"}, "zh-Hans": {"加密货币", "美股", "港股", "A 股", "外汇"}} {
		a.cfg.Language = lang
		a.cfg.ShowTypeColumn = true
		u := ui.NewTester(a.panel, float32(a.panelWidth()), float32(a.panelHeight()))
		for _, label := range labels {
			if !u.HasText(label) {
				t.Errorf("missing %s in %v", label, u.Texts())
			}
		}
		shot(u, "types-"+lang)
		if err := u.Click(a.t("Edit", "编辑")); err != nil || !u.HasText(a.t("Done", "完成")) {
			t.Fatal(err, u.Texts())
		}
		shot(u, "edit-"+lang)
		if err := u.Click(a.t("Done", "完成")); err != nil {
			t.Fatal(err)
		}
		u.Close()
	}
}

func TestSyncNowButton(t *testing.T) {
	a := sample()
	a.cfg.Language = "zh-Hans"
	a.query.Set("new-coin")
	u := ui.NewTester(a.preferences, 680, 520)
	defer u.Close()
	if err := u.Click("立即同步"); err != nil || !u.HasText("请先添加 CoinGecko 密钥再同步币种。") {
		t.Fatal(err, u.Texts())
	}
	a.catalogRequest = a.keys
	bump(a.settings)
	u.Frame()
	if !u.HasText("同步中…") || a.query.Peek() != "new-coin" || a.rankRun != 0 {
		t.Fatal(u.Texts())
	}
}

func TestQuoteTooltip(t *testing.T) {
	a := sample()
	for _, tc := range []struct {
		x    asset
		name string
		q    quote
		want string
	}{
		{asset{Symbol: "bnb"}, "BNB", quote{Cap: 59991904831}, "BNB  $59,991,904,831"},
		{asset{Symbol: "apxusd"}, "apxUSD", quote{}, "APXUSD"},
		{asset{Symbol: "btc"}, "Bitcoin", quote{Stamp: "14:55"}, "BTC  14:55"},
		{asset{ID: "fx:usdcny", Symbol: "USD/CNY"}, "US Dollar / Yuan", quote{}, "USD/CNY  US Dollar / Yuan"},
		{asset{Exchange: "hk", Symbol: "01810"}, "Xiaomi Corporation", quote{}, "01810  Xiaomi Corporation"},
	} {
		if got := a.quoteTooltip(tc.x, tc.name, tc.q); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestTranslucentPanel(t *testing.T) {
	a := sample()
	a.dir = t.TempDir() + "/settings.json"
	prefs := ui.NewTester(a.preferences, 680, 520)
	defer prefs.Close()
	panel := ui.NewTester(a.panel, panelWidth, 324)
	defer panel.Close()
	checkBackground := func(translucent bool) {
		t.Helper()
		panel.Frame()
		_, _, _, alpha := panel.Image().At(10, 10).RGBA()
		if (translucent && (alpha == 0 || alpha == 65535)) || (!translucent && alpha != 65535) {
			t.Fatalf("translucent=%t, alpha=%d", translucent, alpha)
		}
	}
	checkBackground(false)
	if err := prefs.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	if err := prefs.Click("Translucent background"); err != nil {
		t.Fatal(err)
	}
	var saved config
	if !read(a.dir, &saved) || !saved.TranslucentPanel {
		t.Fatal("translucency was not saved")
	}
	checkBackground(false)
	panel.SetVibrancy(true)
	checkBackground(true)
	r, ok := prefs.Find("Panel transparency")
	if !ok || !prefs.HasText("30%") {
		t.Fatal(prefs.Texts())
	}
	y := r.Y + r.H/2
	prefs.Drag(ui.Point{X: r.X + 12, Y: y}, ui.Point{X: r.X + r.W*.7, Y: y})
	if !read(a.dir, &saved) || saved.PanelTransparency < 65 || saved.PanelTransparency > 75 || saved.PanelTransparency != a.cfg.PanelTransparency {
		t.Fatal("drag", r, saved.PanelTransparency, a.cfg.PanelTransparency)
	}
	panel.Frame()
	if _, _, _, alpha := panel.Image().At(10, 10).RGBA(); alpha > 24000 || alpha < 15000 {
		t.Fatal("background alpha", alpha)
	}
	prefs.Key(0, ui.KeyHome)
	checkBackground(false)
	if !read(a.dir, &saved) || saved.PanelTransparency != 0 {
		t.Fatal("keyboard", saved.PanelTransparency)
	}
	prefs.Key(0, ui.KeyRight)
	checkBackground(true)
	panel.SetDark(true)
	checkBackground(true)
	panel.SetPreferences(ui.Preferences{ReduceTransparency: true})
	checkBackground(false)
	panel.SetPreferences(ui.Preferences{HighContrast: true})
	checkBackground(false)
	panel.SetPreferences(ui.Preferences{})
	checkBackground(true)
	a.cfg.Language = "zh-Hans"
	a.lang.Set(a.cfg.Language)
	prefs.Frame()
	prefs.ClickAt(ui.Point{X: r.X + 10 + (r.W-20)*.3, Y: y})
	prefs.Frame()
	shot(prefs, "transparency")
	if err := prefs.Click("半透明背景"); err != nil {
		t.Fatal(err)
	}
	checkBackground(false)
}

func TestQuickFontItems(t *testing.T) {
	a := sample()
	a.dir = t.TempDir() + "/settings.json"
	items := a.quickItems()
	for _, it := range items {
		if it.Label == "Appearance…" {
			t.Fatal("redundant appearance shortcut")
		}
	}
	bold, size := items[2], items[3]
	if bold.Label != "Bold" || bold.Checked || len(size.Submenu) != 5 || !size.Submenu[a.cfg.Appearance.Size-10].Checked {
		t.Fatal("font defaults")
	}
	bold.Checked = true
	bold.Click(bold, nil)
	large := size.Submenu[4]
	large.Click(large, nil)
	items = a.quickItems()
	var saved config
	if !items[2].Checked || !items[3].Submenu[4].Checked || !read(a.dir, &saved) || saved.Appearance.Size != 14 || !saved.Appearance.Bold {
		t.Fatal(saved.Appearance)
	}
}
