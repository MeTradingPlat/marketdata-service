package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestLiveTradeRegistry_CaseE_OldChannelIgnoredAfterMoveAndReset(t *testing.T) {
	wsURL := startFakeDxLinkServerWithTrade(t, nil)
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePoolWithChannels(factory, 2, 2)
	ctx := context.Background()
	if err := pool.SubscribeLive(ctx, "AAPL", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive AAPL: %v", err)
	}
	ch1 := pool.liveChannelFor("AAPL")
	if _, err := pool.moveLiveSymbolChannel(ctx, "AAPL", ch1, time.Now(), 0, time.Now()); err != nil {
		t.Fatalf("moveLiveSymbolChannel: %v", err)
	}
	v1 := 111.0
	ch1.channel.dispatchTrade(rawTradeEvent{Symbol: "AAPL", DayVolume: &v1})
	if entry, ok := pool.LiveDayVolume("AAPL"); ok && entry.Regular != nil {
		t.Fatalf("old channel after move must not populate cache, got %+v", entry)
	}
	if err := pool.SubscribeLive(ctx, "MSFT", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive MSFT: %v", err)
	}
	chM := pool.liveChannelFor("MSFT")
	pool.StopAllLive(ctx)
	v2 := 222.0
	chM.channel.dispatchTrade(rawTradeEvent{Symbol: "MSFT", DayVolume: &v2})
	if entry, ok := pool.LiveDayVolume("MSFT"); ok && entry.Regular != nil {
		t.Fatalf("channel after StopAllLive reset must not populate cache, got %+v", entry)
	}
}
