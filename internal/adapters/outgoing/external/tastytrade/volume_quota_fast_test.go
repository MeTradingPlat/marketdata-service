package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
)

func TestFetchDayVolumes_FastFetchSkipsWaitAndRecords(t *testing.T) {
	useFastTradePasses(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	wsURL := startFakeDxLinkServerWithTrade(t, map[string]float64{"SPY": 123})
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePool(factory, defaultMaxConnections)
	pool.historyLimiter = newHistorySubLimiterWithClock(2, 60*time.Second, func() time.Time { return now })
	pool.historyLimiter.recordChanges(2)

	got := pool.FetchDayVolumes(out.WithFastFetch(context.Background()), []string{"SPY"})
	if got["SPY"] != 123 {
		t.Fatalf("SPY = %d, want 123", got["SPY"])
	}
	pool.historyLimiter.mu.Lock()
	used := pool.historyLimiter.used
	pool.historyLimiter.mu.Unlock()
	if used != 4 {
		t.Fatalf("used = %d, want 4 (2 prior + 1 add + 1 remove)", used)
	}
}
