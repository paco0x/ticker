package main

import (
	"fmt"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
)

const panelWidth = 474

func (a *app) panelWidth() int {
	if a.cfg.ShowTypeColumn {
		return 610
	}
	return panelWidth
}

var (
	typeColumn = s.Of(s.Width(112), s.NoWrap(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	line       = s.Of(s.Align(s.Center), s.Gap(8), s.Width(s.Fill))
	muted      = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(12), s.NoWrap(true))
	strong     = s.Of(s.FontWeight(s.Bold), s.NoWrap(true))
	flex       = s.Of(s.Grow(1), s.Width(0), s.NoWrap(true))
	hover      = s.Of(s.Hover(s.Background(s.Palette.SurfaceHover)), s.Radius(6))
)

func (a *app) panel() {
	hide := func() { a.win.Hide() }
	ui.Shortcut(0, ui.KeyEscape, hide)
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.Shortcut(ui.Cmd, ui.KeyW, hide)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(6)).Children(func() {
		ui.Dynamic(func() {
			a.rev.Get()
			ui.Row().Style(line).Children(func() {
				ui.Text("Ticker").Style(strong, s.FontSize(16))
				ui.Spacer()
				if a.editing {
					ui.MenuButton(a.t("Sort", "排序"), func(m *ui.Menu) {
						for _, k := range []string{"symbol", "market", "follow"} {
							m.Item(a.label(k)).Checked(a.cfg.Mode == k).OnClick(func() { a.cfg.Mode = k; a.persist() })
						}
					})

					ui.PrimaryButton(a.t("Done", "完成")).OnClick(func() { a.editing = false; a.paint() })
				} else {
					if !a.refreshing() {
						ui.Text(a.refreshStatus()).Style(muted).Tooltip(a.t("Last successful quote update", "最近一次成功获取报价"))
					}
					a.refreshButton(false)
					ui.Button(a.t("Edit", "编辑")).OnClick(func() { a.editing = true; a.detailError = ""; a.paint() })
				}
			})
			ui.Divider()
			if a.hasTrendPanel() {
				a.trendPanel()
			}
			ui.Row().Style(line, s.Padding(0, 4)).Children(func() {
				if a.editing {
					ui.Text(fmt.Sprintf(a.t("Pinned · %d", "已固定 · %d"), len(a.cfg.Bar))).Style(muted, flex)
					ui.Text(a.t("Drag to reorder", "拖动整行排序")).Style(muted)
					return
				}
				ui.Text(a.t("Watchlist", "自选")).Style(muted, flex)
				if a.cfg.ShowTypeColumn {
					ui.Text(a.t("Type", "类型")).Style(typeColumn)
				}
				ui.Text(a.t("Price", "价格")).Style(muted, s.Width(103), s.TextAlign(s.End))
				ui.Text(a.t("Change", "涨跌幅")).Style(muted, s.Width(67), s.TextAlign(s.End))
			})
		})
		ui.ScrollView().Style(s.Height(0), s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				a.rev.Get()
				if len(a.cfg.Menu) == 0 {
					ui.Text(a.t("Add instruments in Settings", "请在设置中添加标的")).Style(muted)
				}
				trends := a.hasTrendPanel()
				for _, x := range a.items() {
					if a.editing {
						a.editRow(x)
					} else {
						a.quoteRow(x, trends)
					}
				}
			})
		})
		ui.Divider()
		ui.Dynamic(func() {
			a.rev.Get()
			warnings := a.warnings()
			for _, msg := range warnings {
				short := msg
				if parts := strings.SplitN(msg, " · ", 4); len(parts) == 4 && strings.Count(parts[3], ", ") >= 3 {
					symbols := strings.Split(parts[3], ", ")
					short = strings.Join(parts[:3], " · ") + " · " + strings.Join(symbols[:2], ", ") + fmt.Sprintf(" +%d", len(symbols)-2)
				}
				ui.Text("⚠ "+short).Style(s.Width(s.Fill), s.FontSize(12), s.NoWrap(true), s.TextColor(s.RGB(222, 135, 34))).Tooltip(msg)
			}
			ui.Row().Style(line).Children(func() {
				ui.Button(a.t("Settings", "设置")).OnClick(a.open)
				ui.Spacer()
				if a.detailError != "" {
					ui.Text(a.detailError).Style(muted)
				} else if len(warnings) > 0 && a.last != "" {
					ui.Text(a.t("Some prices may be outdated", "部分价格可能已过期")).Style(muted)
				}
				ui.Spacer()
				ui.Button(a.t("Quit", "退出")).OnClick(mygo.App.Quit)
			})
		})
	})
}
func (a *app) editRow(x asset) {
	pinned := slices.Contains(a.cfg.Bar, x.ID)
	togglePin := func() {
		a.cfg.Bar = toggle(a.cfg.Bar, x.ID)
		a.persist()
	}
	ui.Row().Style(line, hover, s.Height(28), s.Padding(0, 4)).OnClick(togglePin).Drag(x.ID).OnDrop(func(id string, _ ui.Point) { a.move(id, x.ID) }).Children(func() {
		check(pinned, "", func(on bool) {
			if on != slices.Contains(a.cfg.Bar, x.ID) {
				togglePin()
			}
		}).Style(s.Width(20))
		ui.Text(x.label(a.zh())).Style(strong, s.Width(74))
		ui.Text(a.detail(x)).Style(flex)
		ui.Text("≡").Style(muted, s.Width(18), s.TextAlign(s.Center), s.FontSize(16))
	})
}

func (a *app) quoteRow(x asset, trends bool) {
	q := a.prices[x.ID]
	name := a.detail(x)
	symbol := x.label(a.zh())
	tip := x.Symbol + "  " + name + "  " + q.Stamp
	if v := usdCap(x, q, a.rates); v > 0 {
		tip += numbers.Sprintf("  $%.0f", v)
	}
	style := s.Of(s.TextAlign(s.End), s.NoWrap(true))
	delta, c := a.changeStyle(x, q)
	style = s.Of(style, s.TextColor(c))
	points := a.history[x.ID]
	row := ui.Row().Style(line, hover, s.Height(28), s.Padding(0, 4))
	if trends {
		row = row.Style(s.Hover(s.Background(c.Alpha(.09)))).OnHover(func(in bool) {
			if in {
				a.focus.Set(x.ID)
			}
		})
	}
	row.Tooltip(tip).OnClick(func() {
		link := x.detailURL()
		if link == "" || a.openURL(link) != nil {
			a.detailError = a.t("Could not open details", "无法打开详情页")
			bump(a.rev)
		} else if a.detailError != "" {
			a.detailError = ""
			bump(a.rev)
		}
	}).ContextMenu(func(m *ui.Menu) {
		m.Item(x.Symbol + " · " + a.source(x)).Disabled(true)
		if x.kind() == "fx" {
			m.Item("fxapi.app · " + q.Stamp).Disabled(true)
			m.Item(a.t("Change vs. previous day (UTC)", "对比前一日参考价（UTC）")).Disabled(true)
		} else if v := usdCap(x, q, a.rates); v > 0 {
			m.Item(a.t("Market cap ≈ ", "市值约 ") + numbers.Sprintf("$%.0f", v)).Disabled(true)
			if x.currency() != "USD" {
				m.Item(a.t("FX rate as of ", "汇率日期 ") + a.rateDate).Disabled(true)
			}
		} else {
			m.Item(a.t("Market cap unavailable", "美元市值暂无数据")).Disabled(true)
		}
		m.Separator()
		m.Item(a.t("Remove from watchlist", "从下拉菜单移除")).OnClick(func() {
			if slices.Contains(a.cfg.Menu, x.ID) {
				a.selectItem(x)
			}
		})
	}).Children(func() {
		ui.Text(symbol).Style(strong, s.Width(74))
		ui.Text(name).Style(s.Width(0), s.Grow(1), s.SingleLine(true))
		if drawable(points) {
			width := float32(80)
			if x.kind() == "crypto" {
				width = 106
			}
			ui.Box().Style(s.Width(width), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) { drawTrend(p, r, points, c, false) })
		}
		if a.cfg.ShowTypeColumn {
			ui.Text(a.assetType(x)).Style(typeColumn)
		}
		ui.Text(x.price(q.Value, false)).Style(style, strong, s.Width(103))
		ui.Text(delta).Style(style, s.Width(67))
	})
}
func (a *app) assetType(x asset) string {
	switch k := x.kind(); k {
	case "us":
		return a.t("US Stock", "美股")
	case "hk":
		return a.t("Hong Kong Stock", "港股")
	default:
		return a.label(k)
	}
}

func (a *app) label(k string) string {
	labels := map[string][2]string{
		"red": {"Red up, green down", "红涨绿跌"}, "green": {"Green up, red down", "绿涨红跌"},
		"symbol": {"A–Z", "首字母"}, "market": {"Market cap ↓", "市值 ↓"}, "volume": {"24h volume ↓", "24 小时交易量 ↓"}, "follow": {"Follow settings", "跟随设置"},
		"all": {"All sources", "全部来源"}, "crypto": {"Crypto", "加密货币"}, "us": {"US stocks", "美股"}, "hk": {"Hong Kong", "港股"}, "cn": {"A-shares", "A 股"}, "fx": {"Forex", "外汇"},
		"sh": {"Shanghai", "沪市"}, "sz": {"Shenzhen", "深市"}, "bj": {"Beijing", "北交所"}, "nasdaq": {"Nasdaq", "纳斯达克"}, "nyse": {"NYSE", "纽交所"},
		"system": {"System", "跟随系统"}, "en": {"English", "English"}, "zh-Hans": {"简体中文", "简体中文"}}
	v := labels[k]
	return a.t(v[0], v[1])
}
func choice(current string, keys []string, label func(string) string, change func(string)) {
	ui.MenuButton(label(current), func(m *ui.Menu) {
		for _, k := range keys {
			m.Item(label(k)).Checked(k == current).OnClick(func() { change(k) })
		}
	})
}
func (a *app) preferences() {
	ui.Shortcut(ui.Cmd, ui.KeyW, func() { a.prefs.Hide() })
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.Watch(a.query.Get, func(string, string) { a.filter() })
	ui.Column().Style(s.Padding(16), s.Gap(10), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.DynamicOn(a.lang.Get, func(_ string) {
			ui.Dynamic(func() {
				a.settings.Get()
				ui.Row().Style(line).Children(func() {
					ui.Text("Ticker").Style(strong, s.FontSize(17))
					ui.Text(mygo.App.Version()).Style(muted)
					ui.Spacer()
					choice(a.cfg.Language, []string{"system", "en", "zh-Hans"}, a.label, func(k string) { a.cfg.Language = k; a.refreshIssuers(); a.lang.Set(k); a.persist(); a.filter() })
					check(a.login, a.t("Launch at login", "登录时启动"), func(v bool) {
						err := mygo.App.SetOpenAtLogin(v)
						a.login = mygo.App.OpenAtLogin()
						a.loginError = ""
						if a.login != v {
							a.loginError = a.loginHint()
							if err != nil {
								a.loginError += " · " + strings.TrimPrefix(err.Error(), "mygo: ")
							}
						}
						bump(a.settings)
					})
				})
				if a.loginError != "" {
					ui.Text(a.loginError).Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.RGB(222, 135, 34))).Tooltip(a.loginError)
				}
				a.updateRow()
				a.platformSettings()
				ui.Row().Style(line).Children(func() {
					ui.Text(a.t("Watchlist", "自选列表")).Style(strong)
					choice(pick(a.cfg.GreenUp, "red", "green"), []string{"red", "green"}, a.label, func(k string) { a.cfg.GreenUp = k == "green"; a.persist() })
					check(a.cfg.ShowTypeColumn, a.t("Show type column", "显示类型列"), func(v bool) { a.cfg.ShowTypeColumn = v; a.persist() })
				})
				ap := &a.cfg.Appearance
				ui.Row().Style(line).Children(func() {
					ui.Text(a.barName()).Style(strong)
					choice(ap.Style, styles, a.style, func(k string) { ap.Style = k; a.persist() })
					ui.MenuButton(fmt.Sprintf("%d pt", ap.Size), func(m *ui.Menu) {
						for i := 10; i <= 14; i++ {
							m.Item(fmt.Sprintf("%d pt", i)).OnClick(func() { ap.Size = i; a.persist() })
						}
					})
					check(ap.Bold, a.t("Bold", "加粗"), func(v bool) { ap.Bold = v; a.persist() })

					ui.Spacer()
					ui.Text(a.t("Refresh", "刷新间隔")).Style(muted)
					ui.MenuButton(a.interval(a.cfg.Seconds), func(m *ui.Menu) {
						for _, v := range intervals {
							m.Item(a.interval(v)).OnClick(func() { a.setInterval(v) })
						}
					})
				})
			})
			ui.Divider()
			ui.Row().Style(line).Children(func() {
				ui.Text("CoinGecko").Style(strong)
				ui.Dynamic(func() {
					a.settings.Get()
					choice(a.plan, []string{"Demo", "Pro"}, func(s string) string { return s }, func(v string) { a.plan = v; bump(a.settings) })
				})
				add := func() { a.addKeys([]account{{a.plan, strings.TrimSpace(a.draft.Peek())}}) }
				ui.TextInput(a.draft).Placeholder(a.t("Add an API key", "输入新密钥")).Password(true).OnSubmit(add).Style(flex)
				ui.PrimaryButton(a.t("Add", "添加")).OnClick(add)
				ui.Button(a.t("Get key ↗", "获取密钥 ↗")).OnClick(func() { mygo.Shell.OpenExternal("https://www.coingecko.com/en/api") })
			})
			ui.Dynamic(func() {
				a.settings.Get()
				if a.locked {
					ui.Button(a.t("Retry ", "重试") + a.vaultName()).OnClick(func() {
						if keys, e := loadKeys(); e == nil {
							a.keys = &ring{keys: keys}
							a.locked = false
							a.message("")
							a.sync(false)
							a.refresh()
							a.paint()
						}
					})
				}
				if len(a.keys.keys) > 0 {
					ui.ScrollView().Style(s.Height(float32(min(3, len(a.keys.keys))*34)), s.Width(s.Fill)).Children(func() {
						for i, k := range a.keys.keys {
							ui.Row().Style(line, s.Height(34)).Children(func() {
								ui.Text(fmt.Sprintf("%d   %s", i+1, k.Plan)).Style(muted, s.Width(68))
								key := "••••••••"
								if len(k.Key) > 8 {
									key += k.Key[len(k.Key)-4:]
								}
								if a.reveal == i+1 {
									key = k.Key
								}
								ui.Text(key).Style(flex)
								ui.Button(pick(a.reveal == i+1, a.t("Show", "显示"), a.t("Hide", "隐藏"))).OnClick(func() {
									if a.reveal == i+1 {
										a.reveal = 0
									} else {
										a.reveal = i + 1
									}
									bump(a.settings)
								})
								if a.removing == i+1 {
									ui.Button(a.t("Cancel", "取消")).OnClick(func() { a.removing = 0; bump(a.settings) })
									ui.Button(a.t("Confirm", "确认删除")).OnClick(func() { a.editKeys(slices.Delete(slices.Clone(a.keys.keys), i, i+1)) })
								} else {
									ui.Button(a.t("Remove", "移除")).OnClick(func() { a.removing = i + 1; bump(a.settings) })
								}
							})
						}
					})
				}
				if a.notice != "" {
					ui.Text(a.notice).Style(muted)
				}
				ui.Divider()
				ui.Row().Style(line).Children(func() {
					ui.Text(fmt.Sprint(len(a.coins)) + a.t(" coins", " 个代币")).Style(muted)
					ui.Dynamic(func() { a.rev.Get(); a.refreshButton(true) })
					ui.Spacer()
					choice(a.src, []string{"all", "crypto", "us", "hk", "cn", "fx"}, a.label, func(k string) { a.src = k; bump(a.settings); a.filter() })
					choice(a.cfg.Order, []string{"market", "volume", "symbol"}, a.label, func(k string) { a.cfg.Order = k; a.sync(false); a.persist() })
					check(a.selected, fmt.Sprintf(a.t("Selected (%d)", "已选 (%d)"), len(a.cfg.Menu)), func(b bool) { a.selected = b; a.filter() })
				})
			})
			ui.Row().Style(line).Children(func() {
				ui.TextInput(a.query).Placeholder(a.t("Search symbols, names, IDs or currency pairs", "搜索代码、名称、ID 或货币对")).Style(flex)
				ui.Dynamic(func() {
					a.settings.Get()
					syncing := a.catalogRequest == a.keys
					label := a.t("Sync now", "立即同步")
					if syncing {
						label = a.t("Syncing…", "同步中…")
					}
					ui.Button(label).Disabled(syncing).Tooltip(a.t("Update the CoinGecko coin list and repeat this search", "更新 CoinGecko 币种目录并重新搜索")).OnClick(func() {
						a.message("")
						a.syncCatalog(true)
					})
				})
			})
			ui.Row().Style(line, s.Padding(0, 8)).Children(func() {
				ui.Text(a.t("Instrument", "标的")).Style(muted, flex)
				ui.Text(a.t("Source", "来源")).Style(muted, s.Width(100))
				ui.Text(a.t("Watchlist", "下拉菜单")).Style(muted, s.Width(76))
			})
			ui.Divider()
			ui.Dynamic(func() {
				if len(a.rows.Get()) == 0 {
					ui.Text(a.t("No results. Try a different symbol or source.", "没有结果，请尝试其他代码或来源。")).Style(muted)
				}
			})
			ui.List(a.rows, func(x asset) string { return x.ID }, func(x asset, r ui.ListRow) {
				ui.Dynamic(func() { a.settings.Get(); a.resultRow(x) })
			}).RowHeight(46).Style(s.Height(0), s.Grow(1), s.Width(s.Fill))
			ui.Text(a.t("Click a row to add or remove it. Use Edit in the watchlist to pin and reorder.", "点击整行加入或移除自选，在自选列表中点「编辑」可勾选固定项并排序。")).Style(muted)
		})
	})
}
func (a *app) resultRow(x asset) {
	source := a.source(x)
	ui.Row().Style(line, hover, s.Height(46), s.Padding(0, 8)).OnClick(func() { a.selectItem(x) }).Children(func() {
		ui.Text(x.label(a.zh())).Style(strong, s.Width(98))
		ui.Column().Style(flex).Children(func() {
			ui.Text(x.title(a.zh())).Style(s.NoWrap(true))
			sub := x.ID
			if x.kind() == "fx" {
				sub = "fxapi.app"
			} else if x.Exchange != "" {
				sub = x.Symbol + a.t(" · Tencent Finance · ", " · 腾讯行情 · ") + x.currency()
			}
			ui.Text(sub).Style(muted)
		})
		ui.Text(source).Style(muted, s.Width(100))
		check(slices.Contains(a.cfg.Menu, x.ID), "", func(on bool) {
			if on != slices.Contains(a.cfg.Menu, x.ID) {
				a.selectItem(x)
			}
		}).Style(s.Width(76))
	})
}

func check(on bool, label string, fn func(bool)) ui.Element {
	value := ui.NewSignal(on)
	return ui.Checkbox(value, label).OnChange(func() { fn(value.Peek()) })
}
func (a *app) source(x asset) string {
	if x.Exchange != "" {
		return a.label(x.Exchange)
	}
	if x.kind() == "fx" {
		return a.label("fx")
	}
	return "CoinGecko"
}

func (a *app) refreshButton(syncCoins bool) {
	if a.refreshing() {
		ui.Button(a.refreshStatus()).Disabled(true)
		return
	}
	button := ui.Button("↻")
	if syncCoins {
		button = button.Tooltip(a.t("Refresh quotes, listings and rankings", "刷新行情、目录及排名"))
	}
	button.OnClick(func() {
		if a.refreshing() {
			return
		}
		if syncCoins {
			a.sync(true)
		}
		a.refresh()
	})
}
