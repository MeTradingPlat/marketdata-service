package tastytrade

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestLiveTradeRegistry_CaseA_BatchChannelDoesNotPoisonLiveCache(t *testing.T) {
	useFastTradePasses(t)
	var subs atomic.Int32
	wsURL := startTradeCountServer(t, 500, &subs)
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePoolWithChannels(factory, 2, 2)
	ctx := context.Background()
	if err := pool.SubscribeLive(ctx, "AAPL", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive: %v", err)
	}
	chB := pool.liveChannelFor("AAPL")
	chB.mu.Lock()
	for i := len(chB.symbols); i < channelCapacity; i++ {
		chB.symbols[candleKey("PAD"+string(rune('A'+i)), domain.M1)] = struct{}{}
	}
	chB.mu.Unlock()
	if got := pool.FetchDayVolumes(ctx, []string{"AAPL"}); got["AAPL"] != 500 {
		t.Fatalf("first FetchDayVolumes = %v, want 500", got)
	}
	if _, ok := pool.LiveDayVolume("AAPL"); ok {
		t.Fatal("batch Trade on channel A must not populate liveDayVolume")
	}
	if got := pool.FetchDayVolumes(ctx, []string{"AAPL"}); got["AAPL"] != 500 || subs.Load() != 2 {
		t.Fatalf("second FetchDayVolumes = %v subs=%d, want 500 and 2 batch subs", got, subs.Load())
	}
}
