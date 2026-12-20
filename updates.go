package main

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const checkInterval = 6 * time.Hour

// Each timer is owned by the UI thread. A manual check may run even if
// scheduled checks are disabled, but only one installation can be active.
func (a *app) scheduleUpdates() {
	if a.updateTimer != nil {
		a.updateTimer.Stop()
	}
	if a.cfg.DisableUpdates {
		return
	}
	a.checkUpdate(false)
	a.updateTimer = time.AfterFunc(checkInterval, func() { mygo.RunOnMain(a.scheduleUpdates) })
}
func (a *app) checkUpdate(manual bool) {
	if a.busy["update"] || (!manual && a.cfg.DisableUpdates) {
		return
	}
	if !mygo.Updater.Enabled() {
		if manual {
			a.updateStatus = a.t("Install Ticker in a writable Applications folder.", "请将 Ticker 安装到可写的应用程序目录。")
			bump(a.settings)
		}
		return
	}
	a.busy["update"] = true
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	if !manual {
		a.cancelUpdate = cancel
	}
	a.updateStatus = a.t("Checking…", "正在检查…")
	bump(a.settings)
	go func() {
		defer cancel()
		update, err := mygo.Updater.Check(ctx)
		if err == nil && update != nil {
			mygo.RunOnMain(func() {
				a.updateStatus = a.t("Installing ", "正在安装 ") + update.Version + "…"
				bump(a.settings)
			})
			err = update.Install(ctx, nil)
		}
		mygo.RunOnMain(func() {
			delete(a.busy, "update")
			a.cancelUpdate = nil
			switch {
			case err != nil && ctx.Err() == context.Canceled:
				a.updateStatus = ""
			case err != nil:
				a.updateStatus = a.t("Update failed. Try again later.", "更新失败，请稍后重试。")
			case update == nil:
				a.updateStatus = a.t("Up to date", "已是最新版")
			default:
				a.updateStatus = a.t("Restarting…", "正在重启…")
				mygo.App.Relaunch()
			}
			bump(a.settings)
		})
	}()
}

func (a *app) updateRow() {
	ui.Row().Style(line).Children(func() {
		check(!a.cfg.DisableUpdates, a.t("Automatically install updates", "自动安装更新"), func(enabled bool) {
			a.cfg.DisableUpdates = !enabled
			if !enabled && a.cancelUpdate != nil {
				a.cancelUpdate()
			}
			a.persist()
			a.scheduleUpdates()
		})
		ui.Text(a.updateStatus).Style(muted, flex)
		ui.Button(a.t("Check & install", "检查并安装")).Disabled(a.busy["update"]).OnClick(func() { a.checkUpdate(true) })
	})
}
