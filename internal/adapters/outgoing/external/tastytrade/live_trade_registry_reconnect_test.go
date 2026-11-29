package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestLiveTradeRegistry_CaseB_ReconnectInvalidatesOldCacheUntilNewChannelTrade(t *testing.T) {
	useFastTradePasses(t)
	wsURL := startFakeDxLinkServerWithTrade(t, nil)
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePoolWithChannels(factory, 2, 2)
	ctx := context.Background()
	if err := pool.SubscribeLive(ctx, "AAPL", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive: %v", err)
	}
	ch1 := pool.liveChannelFor("AAPL")
	oldVol := 100.0
	ch1.channel.dispatchTrade(rawTradeEvent{Symbol: "AAPL", DayVolume: &oldVol})

	ch2, err := pool.moveLiveSymbolChannel(ctx, "AAPL", ch1, time.Now(), 0, time.Now())
	if err != nil {
		t.Fatalf("moveLiveSymbolChannel: %v", err)
	}
	if got := pool.FetchDayVolumes(ctx, []string{"AAPL"}); len(got) != 0 {
		t.Fatalf("FetchDayVolumes after reconnect = %v, want empty before new channel Trade", got)
	}
	newVol := 250.0
	ch2.channel.dispatchTrade(rawTradeEvent{Symbol: "AAPL", DayVolume: &newVol})
	if got := pool.FetchDayVolumes(ctx, []string{"AAPL"}); got["AAPL"] != 250 {
		t.Fatalf("FetchDayVolumes after new channel Trade = %v, want 250", got)
	}
}
