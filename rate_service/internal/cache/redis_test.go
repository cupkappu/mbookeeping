package cache

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestAsyncRefresherExecutesHandler(t *testing.T) {
	refresher := NewAsyncRefresher(nil, zap.NewNop(), 1, func(_ context.Context, req RefreshRequest) RefreshResult {
		return RefreshResult{
			Base:   req.Base,
			Quote:  req.Quote,
			Value:  123.45,
			Source: "handler",
		}
	})
	defer refresher.Stop()

	resultCh := make(chan RefreshResult, 1)
	refresher.RequestRefresh(RefreshRequest{
		Base:     "USD",
		Quote:    "EUR",
		Callback: resultCh,
	})

	select {
	case result := <-resultCh:
		if result.Value != 123.45 {
			t.Fatalf("unexpected value: %f", result.Value)
		}
		if result.Source != "handler" {
			t.Fatalf("unexpected source: %s", result.Source)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for async refresh result")
	}
}

func TestAsyncRefresherZeroWorkerCountDefaultsToOne(t *testing.T) {
	refresher := NewAsyncRefresher(nil, zap.NewNop(), 0, func(_ context.Context, req RefreshRequest) RefreshResult {
		return RefreshResult{Base: req.Base, Quote: req.Quote, Value: 1}
	})
	defer refresher.Stop()

	resultCh := make(chan RefreshResult, 1)
	refresher.RequestRefresh(RefreshRequest{
		Base:     "BTC",
		Quote:    "USD",
		Callback: resultCh,
	})

	select {
	case <-resultCh:
	case <-time.After(1 * time.Second):
		t.Fatalf("request was not processed")
	}
}
