package service

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"rate_service/internal/provider"

	"go.uber.org/zap"
)

type testProvider struct {
	name        string
	sleep       time.Duration
	calls       atomic.Int32
	pairs       [][2]string
	requireCaps bool
}

func (p *testProvider) Name() string { return p.name }

func (p *testProvider) TTL() time.Duration { return 30 * time.Second }

func (p *testProvider) SupportedPairs() [][2]string { return p.pairs }

func (p *testProvider) Type() string { return "test" }

func (p *testProvider) GetRate(_ context.Context, base, quote string) (*provider.Rate, error) {
	p.calls.Add(1)
	if p.sleep > 0 {
		time.Sleep(p.sleep)
	}
	if p.requireCaps && (strings.ToUpper(base) != base || strings.ToUpper(quote) != quote) {
		return nil, fmt.Errorf("pair not normalized: %s/%s", base, quote)
	}
	if base == "USD" && quote == "EUR" {
		return &provider.Rate{
			Base:      base,
			Quote:     quote,
			Value:     0.9,
			Source:    p.name,
			UpdatedAt: time.Now(),
		}, nil
	}
	return nil, fmt.Errorf("unsupported pair %s/%s", base, quote)
}

func TestGetRateNormalizesPair(t *testing.T) {
	svc := NewRateService(Config{
		Logger:      zap.NewNop(),
		WorkerCount: 1,
	})
	defer svc.Stop()

	p := &testProvider{name: "test", requireCaps: true}
	svc.RegisterProvider(p)

	rate, err := svc.GetRate(context.Background(), "usd", "eur")
	if err != nil {
		t.Fatalf("GetRate failed: %v", err)
	}
	if rate.Base != "USD" || rate.Quote != "EUR" {
		t.Fatalf("expected normalized pair USD/EUR, got %s/%s", rate.Base, rate.Quote)
	}
}

func TestRefreshRateIsNonBlocking(t *testing.T) {
	svc := NewRateService(Config{
		Logger:      zap.NewNop(),
		WorkerCount: 1,
	})
	defer svc.Stop()

	p := &testProvider{
		name:  "test",
		sleep: 200 * time.Millisecond,
	}
	svc.RegisterProvider(p)

	start := time.Now()
	svc.RefreshRate(context.Background(), "usd", "eur")
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("RefreshRate should not block, took %s", elapsed)
	}

	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) {
		if p.calls.Load() > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("expected async refresh to call provider")
}

func TestRegisterProviderDoesNotBlockOnWarmup(t *testing.T) {
	svc := NewRateService(Config{
		Logger:      zap.NewNop(),
		WorkerCount: 1,
	})
	defer svc.Stop()

	p := &testProvider{
		name:  "slow-provider",
		sleep: 250 * time.Millisecond,
		pairs: [][2]string{{"USD", "EUR"}},
	}

	start := time.Now()
	svc.RegisterProvider(p)
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("RegisterProvider should not block on graph warmup, took %s", elapsed)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if p.calls.Load() > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("expected async warmup to call provider")
}
