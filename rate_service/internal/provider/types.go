package provider

import "time"

type timedRateCacheEntry struct {
	Value     float64
	ExpiresAt time.Time
}

// Rate represents an exchange rate between two assets.
type Rate struct {
	Base      string    `json:"base"`
	Quote     string    `json:"quote"`
	Value     float64   `json:"value"`
	Source    string    `json:"source"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Key returns a unique key for caching purposes.
func (r *Rate) Key() string {
	return r.Base + "_" + r.Quote
}

// Edge represents a directed edge in the rate graph.
type Edge struct {
	From   string
	To     string
	Rate   float64
	Source string
	Weight float64 // -log(rate) for shortest path
}

// Pair returns the asset pair.
func (e *Edge) Pair() [2]string {
	return [2]string{e.From, e.To}
}
