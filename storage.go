package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"github.com/egoist/mygo"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Keep the identity of the Swift releases for upgrades and Keychain access.
const bundle = "local.paco.CoinTicker"

func read(path string, dst any) bool {
	b, e := os.ReadFile(path)
	return e == nil && json.Unmarshal(b, dst) == nil
}
func save(path string, value any) error {
	b, e := json.Marshal(value)
	if e != nil {
		return e
	}
	dir := filepath.Dir(path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".pending")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func swiftConfig() (config, error) {
	b, e := exec.Command("/usr/bin/defaults", "export", bundle, "-").Output()
	if e != nil {
		return config{}, e
	}
	return decodePrefs(b)
}
func decodePrefs(b []byte) (config, error) {
	c := initial()
	var flags struct{ CustomOrder, ByMarketCap bool }
	var key string
	found := false
	decoder := xml.NewDecoder(bytes.NewReader(b))
	for {
		tok, e := decoder.Token()
		if e != nil {
			if e == io.EOF {
				break
			}
			return c, e
		}
		tag, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch tag.Name.Local {
		case "key":
			if e = decoder.DecodeElement(&key, &tag); e != nil {
				return c, e
			}
		case "string":
			var v string
			if e = decoder.DecodeElement(&v, &tag); e != nil {
				return c, e
			}
			if key == "coinOrder" {
				c.Order = v
			}
			if key == "tickerLanguage" {
				c.Language = v
			}
		case "data":
			if key != "choices" && key != "appearance" {
				continue
			}
			var s string
			if e = decoder.DecodeElement(&s, &tag); e != nil {
				return c, e
			}
			raw, e := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(s), ""))
			if e != nil {
				return c, e
			}
			if key == "choices" {
				e = json.Unmarshal(raw, &c)
				if e == nil {
					e = json.Unmarshal(raw, &flags)
				}
				found = true
			} else {
				e = json.Unmarshal(raw, &c.Appearance)
			}
			if e != nil {
				return c, e
			}
		}
	}
	if !found {
		return c, errors.New("no watchlist")
	}
	if flags.CustomOrder {
		c.Mode = "manual"
	}
	if flags.ByMarketCap {
		c.Mode = "market"
	}
	c.Menu = append(c.Menu, c.Bar...)
	c.normalize()
	return c, nil
}
func loadKeys() ([]account, error) {
	b, e := mygo.Secrets.Service(bundle).Get("CoinGecko")
	if errors.Is(e, mygo.ErrSecretNotFound) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	var keys []account
	if json.Unmarshal(b, &keys) != nil {
		var k account
		if e = json.Unmarshal(b, &k); e != nil {
			return nil, e
		}
		keys = []account{k}
	}
	for _, k := range keys {
		if !valid(k) {
			return nil, errors.New("invalid key")
		}
	}
	return keys, nil
}
func valid(k account) bool {
	return (k.Plan == "Pro" || k.Plan == "Demo") && k.Key != "" && !strings.ContainsAny(k.Key, " \t\r\n")
}
func storeKeys(keys []account) error {
	vault := mygo.Secrets.Service(bundle)
	if len(keys) == 0 {
		return vault.Delete("CoinGecko")
	}
	b, e := json.Marshal(keys)
	if e != nil {
		return e
	}
	return vault.Set("CoinGecko", b)
}

func loadPreferences(path string, previous func() (config, error)) (config, bool) {
	var c config
	if read(path, &c) {
		return c, false
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if old, err := previous(); err == nil {
			old.normalize()
			_ = save(path, old)
			return old, false
		}
	}
	return initial(), true
}
