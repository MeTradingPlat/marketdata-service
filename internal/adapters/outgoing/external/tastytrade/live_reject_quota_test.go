package tastytrade

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateReject_CaseH_QuotaFailureRetriesAndSucceedsOnSecondPass(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectSendTimeout(25 * time.Millisecond)
	p.historyLimiter = newHistorySubLimiterWithClock(1, 60*time.Second, func() time.Time { return now })
	p.historyLimiter.recordRemoves(1)
	var waits atomic.Int32
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error {
		if waits.Add(1) == 2 {
			p.setRateRejectSendTimeout(0)
			p.historyLimiter.setQuota(10)
		}
		return nil
	})
	drainSubMsgsSentinel(t, ch, subCh)

	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsContainSymbol(msgs, "AAA") || p.rateRejectAttempts(ch) != 2 {
		t.Fatalf("attempts=%d msgs=%+v, want 2 and AAA sent", p.rateRejectAttempts(ch), msgs)
	}
}

func TestRateReject_CaseI_AllPassesFailExhausts3Attempts(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectSendTimeout(20 * time.Millisecond)
	p.setRateRejectClock(func() time.Time { return now }, func(_ context.Context, d time.Duration) error {
		if d == rateRejectResetAfter {
			return context.Canceled
		}
		return nil
	})
	p.historyLimiter = newHistorySubLimiterWithClock(1, 60*time.Second, func() time.Time { return now })
	p.historyLimiter.recordRemoves(1)
	drainSubMsgsSentinel(t, ch, subCh)

	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		t.Fatalf("expected 0 sends, got %d", len(msgs))
	}
	if p.rateRejectAttempts(ch) != 3 || p.rateRejectExhaustedLogs(ch) != 1 || p.rateRejectPending(ch) {
		t.Fatalf("attempts=%d exhausted=%d pending=%v", p.rateRejectAttempts(ch), p.rateRejectExhaustedLogs(ch), p.rateRejectPending(ch))
	}
}
