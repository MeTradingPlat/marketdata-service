package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestRateReject_Max3AttemptsSingleErrorAnd10MinReset(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectClock(func() time.Time { return now }, func(_ context.Context, d time.Duration) error {
		if d == rateRejectResetAfter {
			return context.Canceled
		}
		return nil
	})
	drainSubMsgsSentinel(t, ch, subCh)

	for i := 0; i < 5; i++ {
		p.handleChannelRateReject(pc, ch.channel.id)
		waitRateRejectIdle(t, p, ch)
		drainSubMsgsSentinel(t, ch, subCh)
	}
	if got := p.rateRejectAttempts(ch); got != 3 {
		t.Fatalf("attempts = %d, want 3", got)
	}
	if got := p.rateRejectExhaustedLogs(ch); got != 1 {
		t.Fatalf("exhaustedLogs = %d, want 1", got)
	}

	now = now.Add(10*time.Minute + time.Second)
	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if len(msgs) == 0 || p.rateRejectAttempts(ch) != 1 {
		t.Fatalf("expected reset after 10m, attempts=%d msgs=%d", p.rateRejectAttempts(ch), len(msgs))
	}
}
