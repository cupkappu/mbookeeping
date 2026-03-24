package graph

import "testing"

func TestSplitRateKey(t *testing.T) {
	base, quote, ok := splitRateKey("BTC_USD")
	if !ok {
		t.Fatalf("expected valid key")
	}
	if base != "BTC" || quote != "USD" {
		t.Fatalf("unexpected split: %s/%s", base, quote)
	}

	_, _, ok = splitRateKey("BTCUSD")
	if ok {
		t.Fatalf("expected invalid key without separator")
	}
	_, _, ok = splitRateKey("_USD")
	if ok {
		t.Fatalf("expected invalid key with empty base")
	}
	_, _, ok = splitRateKey("BTC_")
	if ok {
		t.Fatalf("expected invalid key with empty quote")
	}
}

func TestBuildFromRatesIgnoresInvalidKeys(t *testing.T) {
	g := NewRateGraph()
	g.BuildFromRates(map[string]float64{
		"BTC_USD": 42000,
		"BTCUSD":  999,
		"_USD":    1,
		"ETH_":    1,
	}, "test")

	if !g.HasCurrency("BTC") {
		t.Fatalf("expected BTC node to exist")
	}
	if g.HasCurrency("BTCUSD") {
		t.Fatalf("invalid key should not create graph node")
	}

	if _, err := g.FindBestPath("BTC", "USD"); err != nil {
		t.Fatalf("expected path BTC->USD: %v", err)
	}
}
