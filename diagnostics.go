package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strings"
)

type quoteFailure struct {
	err     error
	missing map[string]bool
	at      string
}

func (a *app) recordResult(k string, ids []string, quotes map[string]quote, err error, at string) {
	missing := map[string]bool{}
	for _, id := range ids {
		if _, ok := quotes[id]; !ok {
			missing[id] = true
		}
	}
	if len(missing) == 0 {
		delete(a.failures, k)
		return
	}
	a.failures[k] = quoteFailure{err, missing, at}
}

// Only show known categories. Raw request errors can contain URLs and credentials.
func (a *app) reason(err error) string {
	var dns *net.DNSError
	var network net.Error
	var cert *tls.CertificateVerificationError
	var status httpFailure
	switch {
	case err == nil:
		return a.t("Missing quotes", "缺少报价")
	case errors.As(err, &dns):
		if dns.Timeout() {
			return a.t("DNS timeout", "DNS 解析超时")
		}
		return a.t("DNS lookup failed", "DNS 解析失败")
	case errors.As(err, &status):
		hint := map[int]string{401: a.t("Check API key", "请检查密钥"), 403: a.t("Access denied", "访问被拒绝"), 429: a.t("Rate limited", "请求过于频繁")}[status.code]
		return strings.TrimSpace(fmt.Sprintf("HTTP %d %s", status.code, hint))
	case errors.As(err, &cert):
		return a.t("TLS certificate error", "TLS 证书验证失败")
	case errors.As(err, &network):
		if network.Timeout() {
			return a.t("Request timed out", "请求超时")
		}
		return a.t("Connection failed", "连接失败")
	default:
		return a.t("Invalid response", "响应格式异常")
	}
}

func (a *app) warnings() []string {
	var lines []string
	groups := map[string][]string{}
	needsRates := false
	for _, x := range a.items() {
		k := x.quoteGroup()
		if k == "stock" && x.currency() != "USD" && a.rates[x.currency()] == 0 && (a.cfg.Mode == "market" || a.cfg.Mode == "follow" && a.cfg.Order == "market") {
			needsRates = true
		}
		if k == "crypto" && len(a.keys.keys) == 0 || a.failures[k].missing[x.ID] {
			groups[k] = append(groups[k], x.label(a.zh()))
		}
	}
	for _, k := range []string{"crypto", "stock", "fx"} {
		symbols := groups[k]
		if len(symbols) == 0 {
			continue
		}
		if k == "crypto" && len(a.keys.keys) == 0 {
			if a.locked {
				lines = append(lines, "CoinGecko · "+a.vaultName()+a.t(" unavailable", "不可用"))
			} else {
				lines = append(lines, a.t("Add a CoinGecko key in Settings", "在设置中添加 CoinGecko 密钥"))
			}
			continue
		}
		f := a.failures[k]
		provider := map[string]string{"crypto": "CoinGecko", "stock": a.t("Tencent", "腾讯行情"), "fx": "fxapi.app"}[k]
		lines = append(lines, strings.Join([]string{f.at, provider, a.reason(f.err), strings.Join(symbols, ", ")}, " · "))
	}
	if needsRates {
		lines = append(lines, a.t("Frankfurter · FX rates unavailable for market caps", "Frankfurter · 市值换算汇率不可用"))
	}
	return lines
}

func (a *app) warning() string { return strings.Join(a.warnings(), "\n") }

func (x asset) quoteGroup() string {
	if x.Exchange != "" {
		return "stock"
	}
	return x.kind()
}

func (a *app) refreshStatus() string {
	if a.refreshing() {
		return a.t("Refreshing…", "刷新中…")
	}
	if a.last == "" {
		return a.t("No quotes yet", "暂无报价")
	}
	return a.last
}

func (a *app) panelRows() int {
	rows := len(a.cfg.Menu) + len(a.warnings())
	if a.hasTrendPanel() {
		rows += 3
	}
	return rows
}
func (a *app) warningTip() string {
	if msg := a.warning(); msg != "" {
		return "\n" + msg
	}
	return ""
}

func (a *app) refreshing() bool {
	return a.busy["crypto"] || a.busy["stock"] || a.busy["fx"]
}
