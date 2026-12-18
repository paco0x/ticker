<img src="Assets/Ticker.png" width="112" alt="Ticker">

# Ticker

[English](README.md) · 简体中文

在 macOS 菜单栏查看股票和加密货币行情。支持运行 macOS 15 或更高版本的 Apple Silicon 和 Intel Mac。

## 安装

从 [Releases](https://github.com/paco0x/ticker/releases/latest) 下载 DMG，打开后将 Ticker 拖入「应用程序」。也可以下载 ZIP，解压后把 Ticker.app 移入「应用程序」。从那里启动后，在菜单栏找到 Ticker。

发布版使用临时签名，未经 Apple 公证。如果 macOS 阻止首次启动，请先确认下载来源可信，再按 [Apple 的说明](https://support.apple.com/zh-cn/102445) 打开应用。

如需校验下载文件，请将三个附件保存在同一文件夹，在该目录运行 `shasum -a 256 -c Ticker-*.sha256`。

## 快速上手

- 点击菜单栏中的 Ticker 打开自选列表。再次点击、点击外部或按 Esc 即可关闭。右键或按住 Control 点击可打开设置、刷新行情、调整显示或退出。
- **设置 → 语言** 可选「跟随系统」「English」或「简体中文」。默认跟随系统。系统首选语言为中文时显示简体中文，其他情况下显示英文。
- **股票**无需密钥。试搜 AAPL、BRK.B、00700、600519、000001 或 920001。可按美股、港股、A 股或加密货币筛选来源。
- **加密货币**需要 [CoinGecko API 密钥](https://www.coingecko.com/en/api)。在**设置 → 管理密钥**中可添加多把 Demo 或 Pro 密钥，也可混用。密钥保存在 macOS 钥匙串中，每次请求按顺序轮换。点击眼睛图标查看完整密钥。
- 按名称、代码或 CoinGecko ID 搜索。精准匹配代码的结果排在最前。点击名称或勾选框加入自选。同代码的股票和代币分开保存。

## 自定义菜单栏

点击下拉菜单中的自选项，切换它是否显示在顶部菜单栏。拖动左侧手柄可同步调整两处的顺序。右键可查看市值，也可从两处同时移除该标的。

**排序**可按代码首字母、美元市值或设置中的顺序排列。按美元市值排序时，股票与代币混合排列，缺少市值的标的放在末尾。手动拖动会退出自动排序。设置中默认按市值降序，也可按代币 24 小时交易量或首字母排序。

设置还可调整登录时自动启动、刷新间隔、字号、加粗和符号简写。港股可显示简称，例如理想汽车显示为 LI，查询行情仍使用原代码 02015。

## 行情与隐私

默认每 5 分钟刷新。代币以美元计价，显示 24 小时涨跌。股票按原币种报价，涨跌相对昨收。悬停可查看股票行情时间。缺少报价时显示为「—」。

- [CoinGecko](https://docs.coingecko.com/reference/coins-list) 提供代币目录、排名和[价格](https://docs.coingecko.com/reference/simple-price)。市值排名缓存 7 天，交易量排名缓存 1 天。
- 只搜索加密货币或查看「已选」时，查询仅在本机进行。其他搜索会在输入停顿 300 毫秒或按回车后将搜索词发送给腾讯行情。获取报价时会发送已选股票的代码。腾讯行情的公开搜索和报价接口（smartbox.gtimg.cn 和 qt.gtimg.cn）可能变更、延迟或缺失数据，尚未确认再分发许可。
- 美股名称优先使用 [Nasdaq Trader 官方证券目录](https://www.nasdaqtrader.com/Trader.aspx?id=SymbolDirDefs)，缓存 1 天。缺失时使用腾讯行情英文名或股票代码。
- 自选中有非美元股票时，Ticker 每 6 小时向 [Frankfurter](https://frankfurter.dev/v1/) 查询港币和人民币的每日参考汇率。查询失败时沿用缓存。仅市值换算成美元。

## 构建与发布

安装 Xcode 16 或更高版本，在项目根目录运行以下命令。

```sh
swift test
./build.sh       # dist/Ticker.app
./package.sh     # 同时生成 DMG、ZIP 和 SHA-256 校验文件
```

构建时从 `Assets/Ticker.png` 生成多尺寸图标。默认使用临时签名，更新后 macOS 可能再次请求钥匙串访问权限。如需在本机签名和公证，请将 `SIGN_IDENTITY` 设为 Developer ID Application 签名身份，将 `NOTARY_PROFILE` 设为已保存的 notarytool 配置名称。

推送到 `main` 或向其提交 PR 时，GitHub Actions 只测试和编译。要发布新版，请在通过 CI 的提交上推送版本标签。标签决定安装包版本。

```sh
git tag v0.5.1
git push origin v0.5.1
```
