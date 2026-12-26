package main

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type app struct {
	catalogRequest  *ring
	editing         bool
	preferenceTab   *ui.Signal[int]
	focus           *ui.Signal[string]
	history         map[string][]point
	metalCharts     map[string][]point
	retryChart      map[string]int64
	chartLoads      int
	chartPauseUntil map[string]int64
	openURL         func(string) error
	detailError     string
	platformState
	updateTimer                                 *time.Timer
	updateStatus, loginError                    string
	cancelUpdate                                func()
	issuers                                     map[string]issuer
	cfg                                         config
	dir, cache, src, plan, system, notice, last string
	selected, login, locked, first              bool
	reveal, removing                            int
	rateDate                                    string
	failures                                    map[string]quoteFailure
	prices                                      map[string]quote
	rates                                       map[string]float64
	names                                       map[string]string
	coins                                       []asset
	index                                       map[string]asset
	rank                                        ranks
	keys                                        *ring
	fx                                          fxCache
	metals                                      metalCache
	timer, debounce                             *time.Timer
	nextCatalogSync                             time.Time
	generation, rankRun                         int
	busy                                        map[string]bool
	pending                                     bool
	tray                                        *mygo.Tray
	panelAnchor                                 mygo.Rectangle
	panelDisplay                                mygo.Display
	win, prefs                                  *mygo.Window
	rev, settings                               *ui.Signal[int]
	query, draft, lang                          *ui.Signal[string]
	rows                                        *ui.Signal[[]asset]
}

func newApp() *app {
	return &app{
		preferenceTab:   ui.NewSignal(0),
		metalCharts:     map[string][]point{},
		chartPauseUntil: map[string]int64{}, focus: ui.NewSignal(""), history: map[string][]point{}, retryChart: map[string]int64{},
		openURL: mygo.Shell.OpenExternal, cfg: initial(), src: "all", plan: "Demo", prices: map[string]quote{}, coins: defaults, keys: &ring{}, failures: map[string]quoteFailure{}, busy: map[string]bool{}, rev: ui.NewSignal(0), settings: ui.NewSignal(0), query: ui.NewSignal(""), draft: ui.NewSignal(""), lang: ui.NewSignal("system"), rows: ui.NewSignalFunc([]asset{}, nil),
	}
}
func (a *app) zh() bool {
	return a.cfg.Language == "zh-Hans" || a.cfg.Language == "system" && strings.HasPrefix(a.system, "zh")
}
func (a *app) t(en, zh string) string { return pick(a.zh(), en, zh) }
func bump(s *ui.Signal[int])          { s.Set(s.Peek() + 1) }
func (a *app) message(s string)       { a.notice = s; bump(a.settings) }
func (a *app) start() {
	d, _ := os.UserConfigDir()
	c, _ := os.UserCacheDir()
	a.dir = filepath.Join(d, "Ticker", "settings.json")
	a.cache = filepath.Join(c, "Ticker") + "/"
	a.cfg, a.first = loadPreferences(a.dir, swiftConfig)
	a.cfg.normalize()
	a.lang.Set(a.cfg.Language)
	if langs := mygo.App.PreferredLanguages(); len(langs) > 0 {
		a.system = langs[0]
	}
	a.login = mygo.App.OpenAtLogin()
	var e error
	a.keys.keys, e = loadKeys()
	if e != nil {
		a.locked = true
		a.message(a.vaultName() + a.t(" unavailable", "不可用"))
	}
	if !read(a.cache+"coins", &a.coins) {
		var old []asset
		if read(filepath.Join(c, bundle+".coins.json"), &old) && len(old) > 0 {
			a.coins = old
		}
	}
	read(a.cache+"names", &a.names)
	a.loadTrends(time.Now().Unix())
	read(a.cache+"issuers", &a.issuers)
	var fx exchange
	if read(a.cache+"rates", &fx) {
		a.rates = fx.Rates
		a.rateDate = fx.Date
	}
	a.reindex()
	a.sync(false)
	a.schedule()
	a.refresh()
}
func (a *app) reindex() {
	a.index = map[string]asset{}
	for _, list := range [][]asset{defaults, a.coins, forex} {
		for _, x := range list {
			a.index[x.ID] = x
		}
	}
	a.filter()
}
func (a *app) saveSettings() {
	if a.dir != "" {
		if e := save(a.dir, a.cfg); e != nil {
			a.message(a.t("Settings could not be saved", "设置保存失败"))
		}
	}
}
func (a *app) persist() {
	a.saveSettings()
	a.paint()
	bump(a.settings)
}
func (a *app) editKeys(keys []account) {
	if a.locked {
		a.message(a.t("Reopen Ticker to retry ", "请重新打开 Ticker 重试") + a.vaultName())
		return
	}
	if storeKeys(keys) != nil {
		a.message(a.vaultName() + a.t(" write failed", "写入失败"))
		return
	}
	a.keys = &ring{keys: keys}
	clear(a.retryChart)
	delete(a.chartPauseUntil, "CoinGecko")
	a.draft.Set("")
	a.reveal = 0
	a.removing = 0
	a.message("")
	a.paint()
	a.sync(false)
	a.refresh()
}
func (a *app) addKeys(keys []account) {
	merged := slices.Clone(a.keys.keys)
	for _, k := range keys {
		if !valid(k) {
			a.message(a.t("Invalid key", "无效密钥"))
			return
		}
		if !slices.ContainsFunc(merged, func(x account) bool { return x.Key == k.Key }) {
			merged = append(merged, k)
		}
	}
	if len(merged) == len(a.keys.keys) {
		a.message(a.t("No new keys", "没有新密钥"))
		return
	}
	a.editKeys(merged)
}
func (a *app) named(x asset) asset {
	if x.Exchange == "hk" && a.prices[x.ID].English != "" {
		x.Alias = a.prices[x.ID].English
	}
	if x.kind() == "us" {
		name := a.names[x.Symbol]
		if name == "" {
			name = a.prices[x.ID].English
		}
		if name != "" && name != x.Name {
			x.Alias = x.Name
			x.Name = name
		}
	}
	return x
}
func (a *app) items() []asset {
	xs := make([]asset, 0, len(a.cfg.Menu))
	for _, id := range a.cfg.Menu {
		x, ok := a.index[id]
		if !ok {
			x, ok = a.cfg.Stocks[id]
		}
		if !ok {
			x = asset{ID: id, Symbol: id, Name: id}
		}
		xs = append(xs, a.named(x))
	}
	mode := a.cfg.Mode
	if mode == "follow" {
		mode = a.cfg.Order
	}
	order(xs, mode, a.rank, a.prices, a.rates, a.zh())
	return xs
}
func (a *app) move(from, to string) {
	xs := a.items()
	ids := make([]string, len(xs))
	for i, x := range xs {
		ids[i] = x.ID
	}
	i, j := slices.Index(ids, from), slices.Index(ids, to)
	if i < 0 || j < 0 || i == j {
		return
	}
	a.cfg.Menu = slices.Insert(slices.Delete(ids, i, i+1), j, from)
	a.cfg.Mode = "manual"
	a.persist()
}
func (a *app) selectItem(x asset) {
	a.cfg.selectAsset(x)
	if !slices.Contains(a.cfg.Menu, x.ID) {
		delete(a.history, x.ID)
		delete(a.metalCharts, x.ID)
		delete(a.retryChart, x.ID)
		a.saveTrends()
	}
	a.persist()
	a.filter()
	if slices.Contains(a.cfg.Menu, x.ID) {
		a.refresh()
	}
}
func (a *app) filter() {
	if a.prefs == nil {
		return
	}
	a.generation++
	gen, src, term, sel, zh := a.generation, a.src, a.query.Peek(), a.selected, a.zh()
	if a.debounce != nil {
		a.debounce.Stop()
	}
	selected := a.items()
	base := a.coins
	rank := a.rank
	mode := a.cfg.Order
	a.debounce = time.AfterFunc(260*time.Millisecond, func() {
		var all []asset
		if sel {
			all = selected
		} else {
			all = slices.Concat(base, forex)
			for _, x := range selected {
				if x.Exchange != "" {
					all = append(all, x)
				}
			}
			order(all, mode, rank, nil, nil, zh)
		}
		local := search(all, term, src, zh)
		current := false
		mygo.RunOnMain(func() {
			current = gen == a.generation
			if current {
				a.rows.Set(local)
			}
		})
		if !current {
			return
		}
		q := remoteQuery(term, src, sel)
		if q == "" {
			return
		}
		extra, e := lookup(q, src)
		mygo.RunOnMain(func() {
			if gen != a.generation {
				return
			}
			if e != nil {
				a.message(a.t("Stock search unavailable", "股票搜索暂不可用"))
				return
			}
			out := slices.Clone(local)
			seen := map[string]bool{}
			for _, x := range local {
				seen[x.ID] = true
			}
			for _, x := range extra {
				if !seen[x.ID] && (src == "all" || x.kind() == src) {
					seen[x.ID] = true
					out = append(out, a.named(x))
				}
			}
			// Keep provider matches for transliterations even when names differ.
			sorted := search(out, term, src, zh)
			for _, x := range sorted {
				delete(seen, x.ID)
			}
			for _, x := range out {
				if seen[x.ID] {
					sorted = append(sorted, x)
				}
			}
			a.rows.Set(sorted)
		})
	})
}
func fresh(path string, d time.Duration) bool {
	f, e := os.Stat(path)
	return e == nil && time.Since(f.ModTime()) < d
}

const coinSyncInterval = 7 * 24 * time.Hour

func (r ranks) expired() bool {
	return time.Since(time.Unix(r.Started, 0)) >= coinSyncInterval
}

func (a *app) sync(force bool) {
	if force {
		a.message("")
	}
	if !a.busy["names"] && (force || !fresh(a.cache+"names", 24*time.Hour)) {
		a.busy["names"] = true
		go func() {
			m, e := nasdaq()
			if e == nil && len(m) > 0 {
				save(a.cache+"names", m)
			}
			mygo.RunOnMain(func() {
				a.busy["names"] = false
				if len(m) > 0 {
					a.names = m
					a.paint()
					a.filter()
				}
			})
		}()
	}
	r := a.keys
	a.rankRun++
	run := a.rankRun
	mode := a.cfg.Order
	a.rank = ranks{}
	if mode == "market" || mode == "volume" {
		read(a.cache+mode, &a.rank)
	}
	a.filter()
	if len(r.keys) == 0 {
		return
	}
	a.syncCatalog(force)
	if mode != "market" && mode != "volume" {
		return
	}
	if force || a.rank.Values == nil || a.rank.expired() {
		a.rank = ranks{Started: time.Now().Unix(), Values: map[string]int{}}
	}
	a.nextPage(run)
}

// The catalog can expire independently of rankings, including in A–Z mode.
func (a *app) syncCatalog(force bool) {
	if a.catalogRequest == a.keys {
		return
	}
	if len(a.keys.keys) == 0 {
		a.message(a.t("Add a CoinGecko key to sync coins.", "请先添加 CoinGecko 密钥再同步币种。"))
		return
	}
	if !force {
		if f, err := os.Stat(a.cache + "coins"); err == nil {
			a.nextCatalogSync = f.ModTime().Add(coinSyncInterval)
			if time.Now().Before(a.nextCatalogSync) {
				return
			}
		}
	}
	r := a.keys
	a.catalogRequest = r
	bump(a.settings)
	a.nextCatalogSync = time.Now().Add(coinSyncInterval)
	go func() {
		var xs []asset
		e := r.get("coins/list", &xs)
		mygo.RunOnMain(func() {
			if a.catalogRequest == r {
				a.catalogRequest = nil
			}
			if r != a.keys {
				return
			}
			if e != nil || len(xs) == 0 {
				a.message("CoinGecko · " + a.reason(e))
				return
			}
			a.coins = xs
			a.paint()
			go save(a.cache+"coins", xs)
			a.reindex()
			if force {
				a.message(fmt.Sprintf(a.t("Coin list synced · %d coins", "币种目录已同步 · %d 个币种"), len(xs)))
			} else {
				bump(a.settings)
			}
		})
	}()
}

func (a *app) nextPage(run int) {
	if run != a.rankRun || a.rank.Complete {
		return
	}
	mode, r, page := a.cfg.Order, a.keys, a.rank.Page+1
	sortKey := "market_cap_desc"
	if mode == "volume" {
		sortKey = "volume_desc"
	}
	go func() {
		var xs []marketRow
		e := r.get(fmt.Sprintf("coins/markets?vs_currency=usd&order=%s&per_page=250&page=%d", sortKey, page), &xs)
		mygo.RunOnMain(func() {
			if run != a.rankRun {
				return
			}
			if e != nil {
				a.message(a.t("Ranking sync paused. Check your key or quota.", "排名同步暂停，请检查密钥和额度"))
				return
			}
			m := maps.Clone(a.rank.Values)
			hasData := false
			for i, x := range xs {
				if mode == "volume" && x.Volume != nil {
					m[x.ID] = (page-1)*250 + i + 1
					hasData = true
				} else if mode == "market" && x.Rank > 0 {
					m[x.ID] = x.Rank
					hasData = true
				}
			}
			a.rank.Values = m
			a.rank.Page = page
			a.rank.Complete = len(xs) < 250 || !hasData || page >= 200
			save(a.cache+mode, a.rank)
			a.paint()
			if a.query.Peek() == "" && a.prefs != nil && a.prefs.IsVisible() {
				a.filter()
			}
			if !a.rank.Complete {
				time.AfterFunc(3*time.Second, func() { mygo.RunOnMain(func() { a.nextPage(run) }) })
			}
		})
	}()
}
func (a *app) schedule() {
	if a.timer != nil {
		a.timer.Stop()
	}
	a.timer = time.AfterFunc(time.Duration(a.cfg.Seconds)*time.Second, func() {
		mygo.RunOnMain(func() {
			a.refresh()
			a.schedule()
			if len(a.keys.keys) > 0 {
				if a.rank.Complete && a.rank.expired() {
					a.sync(false)
				} else if !time.Now().Before(a.nextCatalogSync) {
					a.syncCatalog(false)
				}
			}
		})
	})
}
func (a *app) refresh() {
	a.refreshIssuers()
	a.backfill(mygo.RunOnMain)
	groups := map[string][]string{}
	for _, x := range a.items() {
		k := x.quoteGroup()
		groups[k] = append(groups[k], x.ID)
	}
	for k, ids := range groups {
		r := a.keys
		if k == "crypto" && len(r.keys) == 0 {
			continue
		}
		if a.busy[k] {
			a.pending = true
			continue
		}
		a.busy[k] = true
		go func() {
			var rates exchange
			var m map[string]quote
			var err error
			if k == "fx" {
				m, err = a.fx.quotes(ids)
			} else if k == "metal" {
				m, err = a.metals.quotes(ids, func(id string, q quote) {
					mygo.RunOnMain(func() {
						if a.prices[id].Value == 0 && slices.Contains(a.cfg.Menu, id) {
							a.prices[id] = q
							a.paint()
						}
					})
				})
			} else {
				m = map[string]quote{}
				size := 40
				if k == "crypto" {
					size = 50
				}
				for batch := range slices.Chunk(ids, size) {
					var part map[string]quote
					if k == "crypto" {
						part, err = r.coins(batch)
					} else {
						part, err = stockQuotes(batch)
					}
					if err != nil {
						break
					}
					maps.Copy(m, part)
				}
				if k == "stock" && !fresh(a.cache+"rates", 6*time.Hour) {
					b, e := fetch("https://api.frankfurter.dev/v1/latest?base=USD&symbols=CNY,HKD", account{})
					if e == nil && json.Unmarshal(b, &rates) == nil && rates.Rates["CNY"] > 0 && rates.Rates["HKD"] > 0 {
						save(a.cache+"rates", rates)
					} else {
						rates = exchange{}
					}
				}
			}
			mygo.RunOnMain(func() {
				delete(a.busy, k)
				if len(rates.Rates) > 0 {
					a.rates = rates.Rates
					a.rateDate = rates.Date
				}
				if k != "crypto" || a.keys == r {
					now := time.Now()
					a.recordResult(k, ids, m, err, now.Format("15:04:05"))
					if len(m) > 0 {
						maps.Copy(a.prices, m)
						a.recordTrends(m, now.Unix())
						a.last = now.Format("15:04:05")
					}
				}
				a.paint()
				if a.pending && !a.refreshing() {
					a.pending = false
					a.refresh()
				}
			})
		}()
	}
	bump(a.rev)
}

type marketRow struct {
	ID     string
	Rank   int      `json:"market_cap_rank"`
	Volume *float64 `json:"total_volume"`
}
type exchange struct {
	Date  string
	Rates map[string]float64
}
