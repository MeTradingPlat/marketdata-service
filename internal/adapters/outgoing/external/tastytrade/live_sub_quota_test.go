package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestLiveSub_RecordsChangesWithoutWaiting(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	wsURL := startFakeDxLinkServer(t)
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePoolWithChannels(factory, 2, 2)
	pool.historyLimiter = newHistorySubLimiterWithClock(1, 60*time.Second, func() time.Time { return now })
	pool.historyLimiter.recordChanges(1)

	ctx := context.Background()
	if err := pool.SubscribeLive(ctx, "AAPL", now, func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive: %v", err)
	}
	assertLimiterUsed(t, pool.historyLimiter, 4)

	oldCh := pool.liveChannelFor("AAPL")
	if _, err := pool.swapLiveSymbolChannel(ctx, "AAPL", oldCh, now, 0, now); err != nil {
		t.Fatalf("swapLiveSymbolChannel: %v", err)
	}
	assertLimiterUsed(t, pool.historyLimiter, 11)

	pool.StopAllLive(ctx)
	assertLimiterUsed(t, pool.historyLimiter, 13)
}

func TestLiveSubDayVolume_FailureDoesNotRecordChanges(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	p := newTestPool()
	p.historyLimiter = newHistorySubLimiterWithClock(1, 60*time.Second, func() time.Time { return now })
	p.historyLimiter.recordChanges(1)

	ch := &dxLinkChannel{id: 1, client: &DxLinkConn{}}
	p.subscribeLiveDayVolumeAndRecord(ch, "AAPL")
	assertLimiterUsed(t, p.historyLimiter, 1)
}

func assertLimiterUsed(t *testing.T, lim *historySubLimiter, want int) {
	t.Helper()
	lim.mu.Lock()
	got := lim.used
	lim.mu.Unlock()
	if got != want {
		t.Fatalf("limiter used = %d, want %d", got, want)
	}
}
