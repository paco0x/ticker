// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "CoinTicker",
    platforms: [.macOS(.v15)],
    targets: [
        .executableTarget(name: "CoinTicker"),
        .testTarget(name: "CoinTickerTests", dependencies: ["CoinTicker"])
    ]
)
