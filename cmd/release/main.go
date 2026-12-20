// Command release signs a desktop update archive using the MyGo v2 manifest format.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
)

var enc = base64.StdEncoding

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	if len(os.Args) == 3 && os.Args[1] == "keygen" {
		pub, priv, e := ed25519.GenerateKey(rand.Reader)
		must(e)
		f, e := os.OpenFile(os.Args[2], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		must(e)
		_, e = f.WriteString(enc.EncodeToString(priv))
		must(e)
		must(f.Close())
		fmt.Println(enc.EncodeToString(pub))
		return
	}
	if (len(os.Args) != 2 && len(os.Args) != 3) || !regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$").MatchString(os.Args[1]) {
		log.Fatal("expected x.y.z")
	}
	v := os.Args[1]
	pub, e := os.ReadFile("update.pub")
	must(e)
	key, e := enc.DecodeString(strings.TrimSpace(os.Getenv("TICKER_UPDATE_KEY")))
	must(e)
	if len(key) != ed25519.PrivateKeySize {
		log.Fatal("invalid signing key")
	}
	private := ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])
	if enc.EncodeToString(private.Public().(ed25519.PublicKey)) != strings.TrimSpace(string(pub)) {
		log.Fatal("signing key does not match update.pub")
	}
	target, suffix := "darwin-universal", "universal"
	if len(os.Args) == 3 {
		target = os.Args[2]
		if target != "windows-amd64" && target != "windows-arm64" {
			log.Fatal("unsupported target")
		}
		suffix = target
	}
	file := "Ticker-" + v + "-" + suffix + ".tar.gz"
	data, e := os.ReadFile("dist/" + file)
	must(e)
	// MyGo's File.Statement binds the digest to this app, architecture and release.
	statement := fmt.Sprintf("mygo-update-file-2\napp local.paco.CoinTicker\nkind archive\ntarget %s\nversion %s\nfrom \nsha256 %x\n", target, v, sha256.Sum256(data))
	manifest := map[string]any{"version": v, "size": len(data), "url": "https://github.com/paco0x/ticker/releases/download/v" + v + "/" + file, "signature2": enc.EncodeToString(ed25519.Sign(private, []byte(statement)))}
	b, e := json.MarshalIndent(manifest, "", "  ")
	must(e)
	must(os.WriteFile("dist/update-"+target+".json", b, 0644))
}
