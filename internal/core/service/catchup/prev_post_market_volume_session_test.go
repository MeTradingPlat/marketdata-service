package catchup

import (
	"context"
	"errors"
	"testing"
	"time"

	fundamentalscache "github.com/MeTradingPlat/marketdata-service/internal/core/service/fundamentals"
)

func TestRefreshPrevPostMarketVolume_PrefersTheConsolidatedRowOfThatSession(t *testing.T) {
	fundamentals := newFakePrevPostMarketVolumeFundamentals([]string{"AAPL"})
	candles := &fakePrevPostMarketVolumeCandles{err: errors.New("candles should not be read")}
	session := &fakeSessionVolumeRepo{post: map[string]int64{"AAPL": 5_384_000}}

	cache := fundamentalscache.NewFundamentalsCache(nil, nil, nil)
	if err := RefreshPrevPostMarketVolume(context.Background(), candles, session, fundamentals, cache, time.Now()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := fundamentals.upsertedVolumes["AAPL"]; got != 5_384_000 {
		t.Errorf("AAPL upserted = %v, want the consolidated 5384000", got)
	}
	if len(fundamentals.upsertedAttempts) != 0 {
		t.Errorf("attemptedOnly = %v, want none", fundamentals.upsertedAttempts)
	}
}

func TestRefreshPrevPostMarketVolume_FallsBackToCandlesOnlyForMissingSymbols(t *testing.T) {
	fundamentals := newFakePrevPostMarketVolumeFundamentals([]string{"AAPL", "NVDA", "NEWLISTING"})
	candles := &fakePrevPostMarketVolumeCandles{volumes: map[string]int64{"NVDA": 6_600_000}}
	session := &fakeSessionVolumeRepo{post: map[string]int64{"AAPL": 5_384_000}}

	cache := fundamentalscache.NewFundamentalsCache(nil, nil, nil)
	if err := RefreshPrevPostMarketVolume(context.Background(), candles, session, fundamentals, cache, time.Now()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fundamentals.upsertedVolumes["AAPL"] != 5_384_000 || fundamentals.upsertedVolumes["NVDA"] != 6_600_000 {
		t.Errorf("upserted = %v, want the consolidated AAPL and the candle-based NVDA", fundamentals.upsertedVolumes)
	}
	if len(fundamentals.upsertedAttempts) != 1 || fundamentals.upsertedAttempts[0] != "NEWLISTING" {
		t.Errorf("attemptedOnly = %v, want [NEWLISTING]", fundamentals.upsertedAttempts)
	}
}

func TestRefreshPrevPostMarketVolume_ConsolidatedReadErrorPropagatesWithoutWriting(t *testing.T) {
	fundamentals := newFakePrevPostMarketVolumeFundamentals([]string{"AAPL"})
	candles := &fakePrevPostMarketVolumeCandles{err: errors.New("candles should not be read")}
	session := &fakeSessionVolumeRepo{err: errors.New("db down")}

	cache := fundamentalscache.NewFundamentalsCache(nil, nil, nil)
	if err := RefreshPrevPostMarketVolume(context.Background(), candles, session, fundamentals, cache, time.Now()); err == nil {
		t.Fatal("want the consolidated read error to propagate so the refresh is retried")
	}
	if fundamentals.upsertedVolumes != nil || fundamentals.upsertedAttempts != nil {
		t.Errorf("upserted volumes=%v attempts=%v, want nothing written", fundamentals.upsertedVolumes, fundamentals.upsertedAttempts)
	}
}
