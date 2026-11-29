package tastytrade

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateReject_CaseG_RepeatedRejectsCapAt3PassesSingleGoroutine(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectSendTimeout(20 * time.Millisecond)
	p.historyLimiter = newHistorySubLimiterWithClock(1, 60*time.Second, func() time.Time { return now })
	p.historyLimiter.recordRemoves(1)
	inWait, gate := make(chan struct{}), make(chan struct{})
	var waits, active atomic.Int32
	p.setRateRejectClock(func() time.Time { return now }, func(_ context.Context, d time.Duration) error {
		if d == rateRejectResetAfter {
			return context.Canceled
		}
		if active.Add(1) != 1 {
			t.Error("concurrent rate reject goroutines detected")
		}
		defer active.Add(-1)
		waits.Add(1)
		inWait <- struct{}{}
		<-gate
		return nil
	})
	drainSubMsgsSentinel(t, ch, subCh)
	p.handleChannelRateReject(pc, ch.channel.id)
	for i := 0; i < 3; i++ {
		select {
		case <-inWait:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for pass %d", i+1)
		}
		p.handleChannelRateReject(pc, ch.channel.id)
		p.handleChannelRateReject(pc, ch.channel.id)
		gate <- struct{}{}
	}
	waitRateRejectIdle(t, p, ch)
	if waits.Load() != 3 || p.rateRejectAttempts(ch) != 3 || p.rateRejectExhaustedLogs(ch) != 1 {
		t.Fatalf("waits=%d attempts=%d exhausted=%d", waits.Load(), p.rateRejectAttempts(ch), p.rateRejectExhaustedLogs(ch))
	}
}
