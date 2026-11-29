package tastytrade

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestFetchDayVolumes_OverlappingChunksKeepLiveReceiverAndIsolate(t *testing.T) {
	useFastTradePasses(t)
	wsURL := startFakeDxLinkServerWithTrade(t, map[string]float64{"AAA": 11, "BBB": 22})
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePoolWithChannels(factory, 1, 1)
	ctx := context.Background()
	if err := pool.SubscribeLive(ctx, "LIVE", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive: %v", err)
	}
	ch := pool.liveChannelFor("LIVE")

	var wg sync.WaitGroup
	var gotA, gotB map[string]int64
	wg.Add(2)
	go func() { defer wg.Done(); gotA = pool.fetchTradeChunk(ctx, []string{"AAA"}, tradePasses[0]) }()
	go func() { defer wg.Done(); gotB = pool.fetchTradeChunk(ctx, []string{"BBB"}, tradePasses[0]) }()
	wg.Wait()

	if gotA["AAA"] != 11 || len(gotA) != 1 || gotB["BBB"] != 22 || len(gotB) != 1 {
		t.Fatalf("gotA=%v gotB=%v, want isolated maps", gotA, gotB)
	}
	liveVol := 99.0
	ch.channel.dispatchTrade(rawTradeEvent{Symbol: "LIVE", DayVolume: &liveVol})
	if entry, ok := pool.LiveDayVolume("LIVE"); !ok || entry.Regular == nil || *entry.Regular != 99 {
		t.Fatalf("LIVE day volume = %+v ok=%v, want 99", entry, ok)
	}
	if _, ok := pool.LiveDayVolume("AAA"); ok {
		t.Fatal("AAA without live dispatch must not be saved as live day volume")
	}
}
