<img src="Assets/Ticker.png" width="112" alt="Ticker">

# Ticker

macOS 菜单栏股票和加密货币行情工具。支持 macOS 15 及以上版本的 Apple Silicon 和 Intel Mac。

## 安装

从 [Releases](https://github.com/paco0x/ticker/releases) 下载 DMG，打开后将 Ticker 拖入 Applications。也可下载 ZIP 解压后移入应用程序。启动后在菜单栏使用。

GitHub 构建使用临时签名，未经 Apple 公证。若首次启动被拦截，请先确认下载来源，再按 [Apple 的说明](https://support.apple.com/zh-cn/102445) 在「系统设置 → 隐私与安全性」中选择「仍要打开」。

## 使用

左键点击菜单栏图标打开行情，再点一次收起。右键或 Control 点按可打开完整设置、立即刷新、调整刷新间隔和显示样式，或退出 Ticker。点击名称或勾选框加入自选，取消勾选会从下拉菜单和顶部菜单栏同时移除。

- 代币需要 [CoinGecko Demo 或 Pro 密钥](https://www.coingecko.com/en/api)，打开「设置 → 管理密钥」可添加多把同套餐或不同套餐的密钥，点眼睛查看完整内容。密钥保存在系统钥匙串，旧版单密钥可直接读取。目录、排名分页和每批报价共用同一轮询顺序。按名称、符号或 ID 搜索。
- 股票无需密钥。试搜 AAPL、BRK.B、00700、茅台、000001。北交所可试 920001。来源列显示市场，股票与同代码的代币分开保存。
- 「来源」默认全部，可选加密货币、美股、港股或 A 股。选择加密货币或查看「已选」时只在本机搜索。其他情况下停顿 300 毫秒或按回车后会将搜索词发给腾讯行情。已选股票的代码仍会用于报价请求。

## 菜单和排序

点击菜单外部或按 Esc 关闭菜单。点击下拉菜单中的项目切换左侧对勾。右键选择「从下拉菜单移除」可取消自选，同时移除顶部显示。顶部菜单栏只显示打勾的项目，顺序与下拉菜单一致。拖动左侧三横线到目标行调整顺序，松手后自动保存。也可点「排序」按代码 A–Z 排列，或选择「按美元市值排列」随行情刷新自动重排。股票和代币统一按美元市值降序，缺少数据的项目放在末尾。右键查看美元市值。手动拖动会退出自动排序。

股票总市值由腾讯行情提供，代币美元市值随 CoinGecko 报价获取。持有非美元报价的自选股时，用 [Frankfurter](https://frankfurter.dev/v1/) 的每日参考汇率将港币、人民币市值折算为美元，每 6 小时检查更新，失败时沿用缓存。报价仍以原币种显示。

选「跟随设置排序」可恢复自动排序。设置默认按市值降序，也可按代币 24 小时交易量或符号排序。代币搜索优先匹配完整符号。市值排名缓存 7 天，交易量排名缓存 24 小时。

菜单栏可调字号、字重和代币简写。港股优先显示简称或公司短名，数字代码保留在设置副标题中。例如理想汽车显示 LI，仍使用 02015 获取港币报价。可在设置中开启「登录时自动启动」。

## 行情

默认每 5 分钟刷新。代币以美元计价，显示 24 小时涨跌。股票按原币种报价，涨跌相对昨收。悬停查看股票行情时间。刷新失败时提示错误，缺少报价显示为 —。

- CoinGecko 使用 [代币列表](https://docs.coingecko.com/reference/coins-list)、[批量价格](https://docs.coingecko.com/reference/simple-price)和市场排名接口。
- 美股英文名优先使用 [Nasdaq Trader 官方证券目录](https://www.nasdaqtrader.com/Trader.aspx?id=SymbolDirDefs)，缓存一天。缺失时用腾讯行情英文名或股票代码。
- 股票搜索及报价使用腾讯行情的 smartbox.gtimg.cn 和 qt.gtimg.cn。只查搜索匹配项及自选报价，不下载全市场目录。这些公开可访问的接口可能变更、延迟或缺失数据，未确认再分发许可。

## 构建与发布

安装 Xcode 16 或更新版本，在项目根目录运行以下命令。

```sh
swift test
./build.sh       # dist/Ticker.app
./package.sh     # 同时生成 DMG、ZIP 和 SHA-256 校验文件
```

图标源文件为 `Assets/Ticker.png`，构建时自动生成多尺寸 ICNS。默认使用临时签名，重新构建后系统可能要求再次授权钥匙串访问。如有 Developer ID Application 证书，可通过环境变量 `SIGN_IDENTITY` 指定签名身份，并通过 `NOTARY_PROFILE` 指定已配置的 notarytool 钥匙串配置名称来公证安装包。

推送 main 或向 main 提交 PR 时，GitHub Actions 只测试和编译。发布时在通过 CI 的提交上推送新标签，格式为 `v主版本.次版本.修订号`。标签决定安装包版本。示例命令如下。

```sh
git tag v0.4.6
git push origin v0.4.6
```

标签构建通过后自动创建 GitHub Release。在三个附件所在目录运行 `shasum -a 256 -c Ticker-*.sha256` 可核验下载完整性。
