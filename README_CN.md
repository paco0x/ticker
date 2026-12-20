<img src="Assets/Ticker.png" width="112" alt="Ticker">

# Ticker

[English](README.md) · 简体中文

在 Mac 菜单栏查看加密货币、外汇、美股、港股和 A 股行情。支持运行 macOS 15 或更高版本的 Apple Silicon 和 Intel Mac。

## 安装

[下载最新版](https://github.com/paco0x/ticker/releases/latest)，打开 DMG，将 Ticker 拖入「应用程序」，再从那里启动。

Ticker 使用临时签名，未经 Apple 公证。如果 macOS 阻止打开，请先确认下载来源可信，再按 [Apple 的说明](https://support.apple.com/zh-cn/102445) 操作。

## 快速上手

1. 右键点击菜单栏中的 Ticker，打开「设置」。查看股票和外汇无需密钥。查看加密货币时，在设置中添加一把或多把 [CoinGecko Demo 或 Pro 密钥](https://www.coingecko.com/en/api)。
2. 搜索名称或代码，勾选想加入自选列表的标的。选择「外汇」可浏览 USD/CNY、USD/CNH 等 23 个货币对。
3. 点击 Ticker 打开自选列表。点击列表中的标的，可在菜单栏显示或隐藏它。拖动可调整顺序，也可按代码或美元市值排序。

设置中还可调整刷新间隔、外观和登录时自动启动。界面默认跟随系统语言，也可在设置中选择英文或简体中文。

Ticker 启动时及之后每 6 小时检查 GitHub 正式版，验签通过后自动安装并重启。可在设置中关闭自动更新或点击「检查并安装」。更新需要应用所在目录的写入权限。

## 数据与隐私

密钥保存在 macOS 钥匙串中，请求 CoinGecko 时轮换使用。在「加密货币」「外汇」或「已选」中搜索时，查询在本机完成。股票搜索词（含「全部」中的股票查询）和自选股票代码会发送给腾讯行情。股票报价可能延迟。美股名称来自 Nasdaq Trader，查询英文公司名时会将自选港股代码发给 Yahoo Finance，市值换算汇率来自 Frankfurter。

[fxapi.app](https://fxapi.app/) 提供外汇报价。查询历史汇率时会向其发送自选货币对。汇率可能延迟，涨跌幅相对前一天（UTC）的参考价计算。

## 构建

安装 Go 1.27.5 和 Xcode 命令行工具后，依次运行 `go test ./...` 和 `./build.sh` 生成 `dist/Ticker.app`。运行 `./package.sh` 可生成 DMG、ZIP 和 SHA-256 校验文件。
