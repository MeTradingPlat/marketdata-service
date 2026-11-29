package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestFetchDayVolumes_CanceledWaitingQuotaSkipsChannel(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	dialed := false
	pool := NewCandlePool(func(ctx context.Context) (*DxLinkConn, error) {
		dialed = true
		return nil, nil
	}, defaultMaxConnections)
	pool.historyLimiter = newHistorySubLimiterWithClock(2, 60*time.Second, func() time.Time { return now })
	pool.historyLimiter.recordChanges(2)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	got := pool.FetchDayVolumes(ctx, []string{"SPY"})
	if len(got) != 0 || dialed {
		t.Fatalf("got=%v dialed=%v, want empty without dialing", got, dialed)
	}
}

func TestFetchProfileShares_CanceledWaitingQuotaSkipsChannel(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	dialed := false
	pool := NewCandlePool(func(ctx context.Context) (*DxLinkConn, error) {
		dialed = true
		return nil, nil
	}, defaultMaxConnections)
	pool.historyLimiter = newHistorySubLimiterWithClock(2, 60*time.Second, func() time.Time { return now })
	pool.historyLimiter.recordChanges(2)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	got := pool.FetchProfileShares(ctx, []string{"SPY"})
	if len(got) != 0 || dialed {
		t.Fatalf("got=%v dialed=%v, want empty without dialing", got, dialed)
	}
}
