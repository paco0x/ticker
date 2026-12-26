# Ticker

[English](README.md) · 简体中文 · [官网](https://paco0x.github.io/ticker/) · [下载最新版](https://github.com/paco0x/ticker/releases/latest)

在 macOS 菜单栏或 Windows 任务栏查看加密货币、黄金、白银、外汇、美股、港股和 A 股行情。

![Ticker 下拉菜单中的比特币 24 小时走势图和加密货币、股票迷你曲线，使用示例行情](Assets/watchlist-zh-Hans.png)

## 安装

- **macOS 15 及以上** · 打开通用版 DMG，将 Ticker 拖入「应用程序」。支持 Apple Silicon 和 Intel。应用使用自签名证书，尚未通过 Apple 公证。如被拦截，请先核实下载来源，再按 [Apple 的说明](https://support.apple.com/zh-cn/102445) 操作。
- **Windows 10/11** · Intel 或 AMD 电脑下载以 `amd64-setup.exe` 结尾的安装包，Windows on Arm 电脑下载 `arm64-setup.exe`。也可将对应的 ZIP 解压到可写目录，运行 `Ticker.exe`。

## 快速上手

1. 右键点击菜单栏或托盘图标，打开「设置」。股票和外汇无需密钥。查看加密货币时，在「API 密钥」中添加一把或多把 [CoinGecko Demo 或 Pro 密钥](https://www.coingecko.com/en/api)。
2. 搜索名称或代码，点击整行加入自选。左键点击自选标的打开行情页，右键查看信息或移除。代币打开 CoinGecko，股票和外汇打开 TradingView，北交所股票打开东方财富。点「编辑」，单击整行切换固定状态，拖动整行调整顺序，也可按代码或美元市值排序。在「设置 → 外观」中打开「显示类型列」可查看各标的的市场或资产类型。
3. Windows 可在托盘旁选择单栏（上下两项）、双栏（最多四项）、单行（左右两项），也可仅显示托盘图标。价格文字跟随任务栏主题，空间不足时暂时隐藏，有空间后自动恢复。

在「外汇」中搜索 XAU/USD（现货黄金）或 XAG/USD（现货白银），无需密钥。两者均以美元计价，单位为每金衡盎司。Ticker 将 XAU 或 XAG 代码发送给新浪财经，获取[伦敦金](https://finance.sina.com.cn/futures/quotes/XAU.shtml)或[伦敦银](https://finance.sina.com.cn/futures/quotes/XAG.shtml)最近一个交易时段的差价合约（CFD）行情。参考走势按 5 分钟汇总，标注最后数据日期（北京时间），与现货报价可能有差异。获取失败时改用本机采集的最近 24 小时现货报价。

悬停自选行可查看走势。股票显示最近交易日，加密货币和外汇显示近 24 小时。数据不足或价格没有变化时隐藏曲线。

默认红涨绿跌，在「设置 → 外观」中可切换涨跌颜色、开启半透明背景并拖动滑杆预览透明度。右键菜单栏或托盘图标可直接调整字号和加粗。在「设置 → 通用」中调整刷新间隔。

币种目录和排名每 7 天自动同步一次。搜不到新币时，点击搜索框旁的「立即同步」，只更新币种目录并重新搜索。

Ticker 启动时及之后每 6 小时检查 GitHub 正式版，验签通过后自动安装并重启。可在设置中关闭自动更新。

## 隐私

密钥保存在 macOS 钥匙串或 Windows 凭据管理器中，请求时轮换使用。在「加密货币」「外汇」「已选」中搜索时，查询在本机完成。股票搜索词和自选股票代码会发送给腾讯行情。美股名称来自 Nasdaq Trader，Yahoo Finance 接收自选港股代码以查询英文公司名，也接收自选美股代码和货币对以获取分时走势。港股和 A 股走势来自腾讯行情，加密货币走势来自 CoinGecko。市值换算汇率来自 Frankfurter。[fxapi.app](https://fxapi.app/) 接收自选货币对，用于对比前一天的汇率。[Gold API](https://gold-api.com/) 接收所选贵金属代码，直接提供美元报价。贵金属涨跌幅以 fxapi.app 前一日（UTC）参考价为基准，可能与 Gold API 的收盘价有差异。行情可能延迟。

## 构建

使用 Go 1.27.5，运行 `go test ./...`。macOS 安装 Xcode 命令行工具后运行 `./package.sh`。构建 Windows 版可运行 `go run ./cmd/winbuild 0.12.1 amd64`，或将 `amd64` 替换为 `arm64`。产物位于 `dist/`。
