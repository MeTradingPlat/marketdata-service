package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestFetchTradeChunk_UnsubscribeExcludesLiveSymbols(t *testing.T) {
	useFastTradePasses(t)
	wsURL, removedCh, getRemoved := startFakeTradeUnsubscribeServer(t)
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePoolWithChannels(factory, 1, 1)
	ctx := context.Background()
	if err := pool.SubscribeLive(ctx, "LIVE", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive: %v", err)
	}
	_ = pool.fetchTradeChunk(ctx, []string{"LIVE", "NONLIVE"}, tradePasses[0])
	select {
	case <-removedCh:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for unsubscribeTrade")
	}
	removedTrades := getRemoved()
	if len(removedTrades) != 1 || removedTrades[0] != "NONLIVE" {
		t.Fatalf("removedTrades = %v, want [NONLIVE]", removedTrades)
	}
}
