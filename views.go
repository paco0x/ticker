package main

import (
	"fmt"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"time"
)

const (
	panelWidth      = 420
	typeColumnWidth = 112
	panelRowHeight  = 44
)

func (a *app) panelHeight() int {
	// Padding, two button bars, dividers and four gaps.
	h := 2*13 + 2*27 + 2 + 4*7 + len(a.warnings())*24
	if a.hasTrendPanel() {
		h += 80 + 7
	} else if a.editing {
		h += 24
	}
	return max(324, h+max(1, len(a.cfg.Menu))*panelRowHeight)
}

func (a *app) panelWidth() int {
	if a.cfg.ShowTypeColumn {
		return panelWidth + typeColumnWidth + 8
	}
	return panelWidth
}

var (
	panelButton = s.Of(s.Height(27), s.Padding(0, 10), s.Radius(7), s.BorderWidth(0), s.Background(s.Palette.Text.Alpha(.065)), s.FontSize(12), s.FontWeight(s.Medium))
	panelLabel  = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.SingleLine(true))
	typeColumn  = s.Of(s.Width(typeColumnWidth), s.NoWrap(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	line        = s.Of(s.Align(s.Center), s.Gap(8), s.Width(s.Fill))
	muted       = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(12), s.NoWrap(true))
	strong      = s.Of(s.FontWeight(s.Bold), s.NoWrap(true))
	flex        = s.Of(s.Grow(1), s.Width(0), s.NoWrap(true))
	hover       = s.Of(s.Hover(s.Background(s.Palette.SurfaceHover)), s.Radius(6))
)

func (a *app) panel() {
	hide := func() { a.win.Hide() }
	ui.Shortcut(0, ui.KeyEscape, hide)
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.Shortcut(ui.Cmd, ui.KeyW, hide)
	ctx := ui.Current()
	material := ctx.Vibrancy()
	ctx.Root().Style(s.Dynamic(func() s.Attr {
		if material.Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))
	background := s.Dynamic(func() s.Attr {
		a.rev.Get()
		prefs := ctx.Preferences()
		if a.cfg.TranslucentPanel && material.Get() && !prefs.ReduceTransparency && !prefs.HighContrast {
			alpha := 1 - float32(a.cfg.PanelTransparency)/100
			return s.Background(s.LightDark(s.RGB(248, 248, 250).Alpha(alpha), s.RGB(28, 29, 33).Alpha(alpha)))
		}
		return s.Background(s.LightDark(s.Hex("#f8f8fa"), s.Hex("#1c1d21")))
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(13), s.Gap(7), background).Children(func() {
		ui.Dynamic(func() {
			a.rev.Get()
			ui.Row().Style(line).Children(func() {
				ui.Text("Ticker").Style(strong, s.FontSize(17))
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
					ui.Button(a.t("Edit", "编辑")).Style(panelButton).OnClick(func() { a.editing = true; a.detailError = ""; a.paint() })
				}
			})
			ui.Divider()
			if a.hasTrendPanel() {
				a.trendPanel()
			}
			if a.editing {
				ui.Row().Style(line, s.Padding(0, 7)).Children(func() {
					ui.Text(fmt.Sprintf(a.t("Pinned · %d", "已固定 · %d"), len(a.cfg.Bar))).Style(muted, flex)
					ui.Text(a.t("Drag to reorder", "拖动整行排序")).Style(muted)
				})
			}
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
				ui.Button(a.t("Settings", "设置")).Style(panelButton).OnClick(a.open)
				ui.Spacer()
				if a.detailError != "" {
					ui.Text(a.detailError).Style(muted)
				} else if len(warnings) > 0 && a.last != "" {
					ui.Text(a.t("Some prices may be outdated", "部分价格可能已过期")).Style(muted)
				}
				ui.Spacer()
				ui.Button(a.t("Quit", "退出")).Style(panelButton).OnClick(mygo.App.Quit)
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
	ui.Row().Style(line, hover, s.Height(panelRowHeight), s.Padding(0, 7)).OnClick(togglePin).Drag(x.ID).OnDrop(func(id string, _ ui.Point) { a.move(id, x.ID) }).Children(func() {
		check(pinned, "", func(on bool) {
			if on != slices.Contains(a.cfg.Bar, x.ID) {
				togglePin()
			}
		}).Style(s.Width(20))
		instrumentLabel(x.label(a.zh()), a.detail(x))
		ui.Text("≡").Style(muted, s.Width(18), s.TextAlign(s.Center), s.FontSize(16))
	})
}

func instrumentLabel(symbol, name string) {
	ui.Column().Style(s.Width(0), s.Grow(1), s.Gap(2)).Children(func() {
		ui.Text(symbol).Style(panelLabel, s.Width(s.Fill))
		ui.Text(name).Style(muted, s.FontSize(11.5), s.SingleLine(true), s.Width(s.Fill))
	})
}

func (a *app) quoteTooltip(x asset, name string, q quote) string {
	symbol := strings.ToUpper(strings.TrimSpace(x.Symbol))
	parts := []string{symbol}
	if name = strings.TrimSpace(name); x.kind() != "crypto" && name != "" {
		parts = append(parts, name)
	}
	if q.Stamp != "" {
		parts = append(parts, q.Stamp)
	}
	if pts := a.metalCharts[x.ID]; len(pts) > 0 {
		parts = append(parts, a.t("Sina CFD reference chart through ", "新浪财经 CFD 参考走势截至 ")+
			time.Unix(pts[len(pts)-1].Time, 0).In(beijingTime).Format("01-02 15:04 UTC+8"))
	}
	if v := usdCap(x, q, a.rates); v > 0 {
		parts = append(parts, numbers.Sprintf("$%.0f", v))
	}
	return strings.Join(parts, "  ")
}

func (a *app) quoteRow(x asset, trends bool) {
	q := a.prices[x.ID]
	name := a.detail(x)
	symbol := x.label(a.zh())
	style := s.Of(s.TextAlign(s.End), s.NoWrap(true))
	delta, c := a.changeStyle(x, q)
	points := a.chartPoints(x.ID)
	row := ui.Row().Style(line, hover, s.Height(panelRowHeight), s.Padding(0, 7))
	if trends {
		row = row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(.065)))).OnHover(func(in bool) {
			if in {
				a.focus.Set(x.ID)
			}
		})
	}
	row.Tooltip(a.quoteTooltip(x, name, q)).OnClick(func() {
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
			m.Item(x.fxSource() + " · " + q.Stamp).Disabled(true)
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
		instrumentLabel(symbol, name)
		if a.cfg.ShowTypeColumn {
			ui.Text(a.assetType(x)).Style(typeColumn)
		}
		ui.Box().Style(s.Width(128), s.Height(27)).Draw(func(p *ui.Painter, r ui.Rect) { drawTrend(p, r, points, c, false) })
		ui.Column().Style(s.Width(104), s.Gap(2)).Children(func() {
			ui.Text(x.price(q.Value, false)).Style(style, panelLabel, s.Width(s.Fill))
			ui.Text(delta).Style(style, s.FontSize(12), s.TextColor(c), s.Width(s.Fill))
		})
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

const (
	watchlistTab = iota
	appearanceTab
	generalTab
	keysTab
)

func (a *app) preferences() {
	ui.Shortcut(ui.Cmd, ui.KeyW, func() { a.prefs.Hide() })
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.Watch(a.query.Get, func(string, string) { a.filter() })
	ui.Watch(a.preferenceTab.Get, func(int, int) { a.reveal, a.removing = 0, 0 })
	ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.DynamicOn(a.lang.Get, func(_ string) {
			ui.Row().Style(line).Children(func() {
				ui.Text("Ticker").Style(strong, s.FontSize(17), s.Width(80))
				ui.Spacer()
				ui.Segmented(a.preferenceTab, a.t("Watchlist", "自选"), a.t("Appearance", "外观"), a.t("General", "通用"), a.t("API keys", "API 密钥")).Label(a.t("Settings", "设置"))
				ui.Spacer()
				ui.Text(mygo.App.Version()).Style(muted, s.Width(80), s.TextAlign(s.End))
			})
			ui.Divider()
			ui.Dynamic(func() {
				a.settings.Get()
				if a.notice != "" {
					ui.Text(a.notice).Style(muted, s.Width(s.Fill)).Tooltip(a.notice)
				}
			})
			ui.DynamicOn(a.preferenceTab.Get, func(tab int) {
				switch tab {
				case watchlistTab:
					a.watchlistSettings()
				case appearanceTab:
					ui.Dynamic(func() { a.settings.Get(); a.appearanceSettings() })
				case generalTab:
					ui.Dynamic(func() { a.settings.Get(); a.generalSettings() })
				case keysTab:
					a.keySettings()
				}
			})
		})
	})
}

func settingsGroup(title string, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(16), s.Radius(12), s.Background(s.Palette.Text.Alpha(.04))).Children(func() {
		ui.Text(title).Style(strong, s.FontSize(14))
		content()
	})
}

func settingRow(label string, control func()) {
	ui.Row().Style(line, s.Height(32)).Children(func() {
		ui.Text(label).Style(flex)
		control()
	})
}

func settingSwitch(on bool, label string, change func(bool)) {
	value := ui.NewSignal(on)
	ui.Row().Style(line, s.Height(30)).Children(func() {
		ui.Text(label).Style(flex).OnClick(func() { change(!on) })
		ui.Switch(value, "").Label(label).OnChange(func() { change(value.Peek()) })
	})
}

func (a *app) transparencySlider() {
	value := ui.NewSignal(float64(a.cfg.PanelTransparency))
	dragging, preview := false, false
	finish := func() {
		if !dragging {
			return
		}
		dragging = false
		if preview {
			a.win.Hide()
			preview = false
		}
		a.saveSettings()
	}
	ui.OnCleanup(finish)
	settingRow(a.t("Transparency", "透明度"), func() {
		ui.StepSlider(value, 0, 100, 1).Label(a.t("Panel transparency", "下拉菜单透明度")).Style(s.Width(212)).OnPress(func(down bool) {
			if down {
				dragging = true
				preview = a.previewPanel()
			} else {
				finish()
			}
		}).OnChange(func() {
			a.cfg.PanelTransparency = int(value.Peek())
			bump(a.rev)
			if !dragging {
				a.saveSettings()
			}
		})
		ui.Text(func() string { return fmt.Sprintf("%.0f%%", value.Get()) }).Style(muted, s.Width(40), s.TextAlign(s.End))
	})
}

func (a *app) appearanceSettings() {
	settingsGroup(a.t("Watchlist panel", "下拉菜单"), func() {
		settingRow(a.t("Change colors", "涨跌颜色"), func() {
			choice(pick(a.cfg.GreenUp, "red", "green"), []string{"red", "green"}, a.label, func(k string) { a.cfg.GreenUp = k == "green"; a.persist() })
		})
		settingSwitch(a.cfg.ShowTypeColumn, a.t("Show type column", "显示类型列"), func(v bool) { a.cfg.ShowTypeColumn = v; a.persist() })
		settingSwitch(a.cfg.TranslucentPanel, a.t("Translucent background", "半透明背景"), a.setTranslucentPanel)
		if a.cfg.TranslucentPanel {
			a.transparencySlider()
		}
	})
	settingsGroup(a.barName(), func() {
		a.platformSettings()
		ap := &a.cfg.Appearance
		settingRow(a.t("Symbol format", "代码格式"), func() {
			choice(ap.Style, styles, a.style, func(k string) { ap.Style = k; a.persist() })
		})
		settingRow(a.t("Font size", "字号"), func() {
			ui.MenuButton(fmt.Sprintf("%d pt", ap.Size), func(m *ui.Menu) {
				for i := 10; i <= 14; i++ {
					m.Item(fmt.Sprintf("%d pt", i)).Checked(i == ap.Size).OnClick(func() { ap.Size = i; a.persist() })
				}
			})
		})
		settingSwitch(ap.Bold, a.t("Bold", "加粗"), func(v bool) { ap.Bold = v; a.persist() })
	})
}

func (a *app) generalSettings() {
	settingsGroup(a.t("General", "通用"), func() {
		settingRow(a.t("Language", "语言"), func() {
			choice(a.cfg.Language, []string{"system", "en", "zh-Hans"}, a.label, func(k string) { a.cfg.Language = k; a.refreshIssuers(); a.lang.Set(k); a.persist(); a.filter() })
		})
		settingRow(a.t("Refresh interval", "刷新间隔"), func() {
			ui.MenuButton(a.interval(a.cfg.Seconds), func(m *ui.Menu) {
				for _, v := range intervals {
					m.Item(a.interval(v)).OnClick(func() { a.setInterval(v) })
				}
			})
		})
		settingSwitch(a.login, a.t("Launch at login", "登录时启动"), func(v bool) {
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
		if a.loginError != "" {
			ui.Text(a.loginError).Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.RGB(222, 135, 34))).Tooltip(a.loginError)
		}
	})
	settingsGroup(a.t("Updates", "软件更新"), a.updateRow)
}

func (a *app) keySettings() {
	ui.Text("CoinGecko").Style(strong, s.FontSize(15))
	ui.Text(a.t("Required for crypto quotes only. Keys are stored in ", "仅加密货币行情需要密钥，密钥保存在系统") + a.vaultName()).Style(muted)
	ui.Row().Style(line).Children(func() {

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
			ui.ScrollView().Style(s.Height(float32(min(7, len(a.keys.keys))*34)), s.Width(s.Fill)).Children(func() {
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

	})
}

func (a *app) watchlistSettings() {
	ui.Dynamic(func() {
		a.settings.Get()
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
}

func (a *app) resultRow(x asset) {
	source := a.source(x)
	ui.Row().Style(line, hover, s.Height(46), s.Padding(0, 8)).OnClick(func() { a.selectItem(x) }).Children(func() {
		ui.Text(x.label(a.zh())).Style(strong, s.Width(98))
		ui.Column().Style(flex).Children(func() {
			ui.Text(x.title(a.zh())).Style(s.NoWrap(true))
			sub := x.ID
			if x.kind() == "fx" {
				sub = x.fxSource()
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
		button := ui.Button(a.refreshStatus()).Disabled(true)
		if !syncCoins {
			button.Style(panelButton)
		}
		return
	}
	button := ui.Button("↻")
	if !syncCoins {
		button = button.Style(panelButton)
	}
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
