# Shared by the universal build and the disposable update test.
pkg=github.com/egoist/mygo
feed=https://github.com/paco0x/ticker/releases/latest/download/update-darwin-universal.json
public_key=$(cat update.pub)
flags="-X $pkg.production=1 -X $pkg.packageName=Ticker -X $pkg.packageIdentifier=local.paco.CoinTicker -X $pkg.packageVersion=$version"
flags+=" -X $pkg.packageUpdateFeed=$feed -X $pkg.packageUpdateKey=$public_key -X $pkg.packageUpdateTarget=darwin-universal"
