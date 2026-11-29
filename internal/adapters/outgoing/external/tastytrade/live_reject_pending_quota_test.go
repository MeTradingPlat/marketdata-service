package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestRateReject_OnePendingAndQuotaAndNonBlocking(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	gate := make(chan struct{})
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error { <-gate; return nil })
	p.historyLimiter = newHistorySubLimiterWithClock(10, 60*time.Second, func() time.Time { return now })
	drainSubMsgsSentinel(t, ch, subCh)

	done := make(chan struct{})
	go func() {
		pc.conn.handleError(context.Background(), inboundEnvelope{Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your SUBSCRIPTION RATE IS TOO HIGH"})
		pc.conn.handleError(context.Background(), inboundEnvelope{Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "other error"})
		close(done)
	}()
	<-done
	p.handleChannelRateReject(pc, ch.channel.id)
	close(gate)
	waitRateRejectIdle(t, p, ch)
	drainSubMsgsSentinel(t, ch, subCh)
	if got := p.rateRejectAttempts(ch); got != 1 {
		t.Fatalf("attempts = %d, want 1 (single pending)", got)
	}
	assertLimiterUsed(t, p.historyLimiter, 3)
}
