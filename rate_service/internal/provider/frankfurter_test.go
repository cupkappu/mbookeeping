package provider

import "testing"

func TestFrankfurterSupportedPairsRespectsCurrencyWhitelist(t *testing.T) {
	provider := NewFrankfurterProviderWithCurrencies("frankfurter", 0, []string{"EUR", "USD", "GBP"})

	pairs := provider.SupportedPairs()
	if len(pairs) == 0 {
		t.Fatalf("expected supported pairs to be filtered, not empty")
	}

	for _, pair := range pairs {
		if pair[0] != "EUR" && pair[0] != "USD" && pair[0] != "GBP" {
			t.Fatalf("unexpected base currency in pair %v", pair)
		}
		if pair[1] != "EUR" && pair[1] != "USD" && pair[1] != "GBP" {
			t.Fatalf("unexpected quote currency in pair %v", pair)
		}
	}
}
