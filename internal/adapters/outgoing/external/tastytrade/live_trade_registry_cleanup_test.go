package tastytrade

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestLiveTradeRegistry_CaseD_UnsubscribeTradeChunkProtectsOnlyRegisteredChannel(t *testing.T) {
	var mu sync.Mutex
	removed := make(map[int][]string)
	notify := make(chan struct{}, 2)
	wsURL := startTradeRemoveCaptureServer(t, &mu, removed, notify)
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePoolWithChannels(factory, 2, 2)
	ctx := context.Background()
	if err := pool.SubscribeLive(ctx, "AAPL", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive: %v", err)
	}
	chB := pool.liveChannelFor("AAPL")
	chC, err := pool.allocator.allocateExcluding(ctx, chB, candleKey("AAPL", domain.M1))
	if err != nil {
		t.Fatalf("allocateExcluding: %v", err)
	}
	pool.unsubscribeTradeChunk(chB, []string{"AAPL"}, nil)
	pool.unsubscribeTradeChunk(chC, []string{"AAPL"}, nil)
	select {
	case <-notify:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for Trade remove")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(removed[chB.channel.id]) != 0 {
		t.Fatalf("must not remove Trade on live channel %d, got %v", chB.channel.id, removed[chB.channel.id])
	}
	if len(removed[chC.channel.id]) != 1 || removed[chC.channel.id][0] != "AAPL" {
		t.Fatalf("must remove Trade on non-live channel %d, got %v", chC.channel.id, removed[chC.channel.id])
	}
}
