package main

import "testing"

func TestMergeProviderConfigAddsCurrencies(t *testing.T) {
	base := map[string]interface{}{
		"ttl": 60,
	}
	merged := mergeProviderConfig(base, []string{"USD", "EUR"})

	if got := merged["ttl"]; got != 60 {
		t.Fatalf("expected ttl to be preserved, got %v", got)
	}

	currencies, ok := merged["currencies"].([]interface{})
	if !ok {
		t.Fatalf("expected currencies to be []interface{}, got %T", merged["currencies"])
	}
	if len(currencies) != 2 {
		t.Fatalf("expected 2 currencies, got %d", len(currencies))
	}
	if currencies[0] != "USD" || currencies[1] != "EUR" {
		t.Fatalf("unexpected currencies: %v", currencies)
	}
}

func TestMergeProviderConfigCopiesInput(t *testing.T) {
	base := map[string]interface{}{
		"ttl": 30,
	}
	merged := mergeProviderConfig(base, nil)
	merged["ttl"] = 120

	if base["ttl"] != 30 {
		t.Fatalf("base config should not be mutated")
	}
}
