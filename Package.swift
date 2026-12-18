// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Ticker",
    platforms: [.macOS(.v15)],
    targets: [
        .executableTarget(name: "Ticker"),
        .testTarget(name: "TickerTests", dependencies: ["Ticker"])
    ]
)
