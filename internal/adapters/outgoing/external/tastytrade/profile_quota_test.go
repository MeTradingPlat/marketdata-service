package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestFetchProfileShares_SuccessRecordsQuota(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	wsURL := startFakeProfileServer(t)
	factory, _ := newTestConnFactory(t, wsURL)
	pool := NewCandlePool(factory, defaultMaxConnections)
	pool.historyLimiter = newHistorySubLimiterWithClock(10, 60*time.Second, func() time.Time { return now })
	got := pool.FetchProfileShares(context.Background(), []string{"SPY"})
	if got["SPY"] != 1000 {
		t.Fatalf("SPY shares = %d, want 1000", got["SPY"])
	}
	assertLimiterUsed(t, pool.historyLimiter, 2)
}
