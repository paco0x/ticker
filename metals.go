package main

import (
	"encoding/json"
	"errors"
	"time"
)

func metalSymbol(id string) string {
	switch id {
	case "fx:XAU/USD":
		return "XAU"
	case "fx:XAG/USD":
		return "XAG"
	}
	return ""
}

func (x asset) fxSource() string {
	if metalSymbol(x.ID) != "" {
		return "Gold API · fxapi.app"
	}
	return "fxapi.app"
}

type spotMetal struct {
	Symbol, Currency string
	Price            float64
	UpdatedAt        time.Time
}

// Use direct USD spot quotes. Inverting a rounded USD/XAU rate loses precision.
type metalCache struct {
	refs fxCache
	next time.Time
}

func (c *metalCache) spot(symbol string) (spotMetal, error) {
	// Gold API permits at most one request per second.
	time.Sleep(time.Until(c.next))
	c.next = time.Now().Add(time.Second)
	b, err := fetch("https://api.gold-api.com/price/"+symbol, account{})
	var v spotMetal
	if err != nil {
		return v, err
	}
	if json.Unmarshal(b, &v) != nil || v.Symbol != symbol || v.Currency != "USD" || v.Price <= 0 || v.UpdatedAt.IsZero() {
		return spotMetal{}, errors.New("invalid metal quote")
	}
	return v, nil
}

func (c *metalCache) quotes(ids []string, onSpot func(string, quote)) (map[string]quote, error) {
	out := map[string]quote{}
	spots := make(map[string]spotMetal)
	var failure error
	for _, id := range ids {
		symbol := metalSymbol(id)
		if symbol == "" {
			continue
		}
		v, err := c.spot(symbol)
		if err != nil {
			failure = err
			continue
		}
		spots[id] = v
		if onSpot != nil {
			onSpot(id, quote{Value: v.Price, Stamp: v.UpdatedAt.Local().Format(time.DateTime)})
		}
	}
	// Never delay a spot price for another metal's previous-day lookup.
	for id, v := range spots {
		out[id] = c.refs.referenceQuote(id, v.Price, v.UpdatedAt)
	}
	return out, failure
}
