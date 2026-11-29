package tastytrade

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateReject_CaseL_ExhaustedStartsCooldownAndNewRoundSends(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectSendTimeout(20 * time.Millisecond)
	p.historyLimiter = newHistorySubLimiterWithClock(1, 60*time.Second, func() time.Time { return now })
	p.historyLimiter.recordRemoves(1)
	inCooldown, releaseCooldown := make(chan struct{}), make(chan struct{})
	var once sync.Once
	var shortWaits, longWaits atomic.Int32
	p.setRateRejectClock(func() time.Time { return now }, func(_ context.Context, d time.Duration) error {
		if d == rateRejectResetAfter {
			longWaits.Add(1)
			once.Do(func() { close(inCooldown) })
			<-releaseCooldown
			p.setRateRejectSendTimeout(0)
			p.historyLimiter.setQuota(10)
			return nil
		}
		shortWaits.Add(1)
		return nil
	})
	drainSubMsgsSentinel(t, ch, subCh)

	p.handleChannelRateReject(pc, ch.channel.id)
	select {
	case <-inCooldown:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cooldown")
	}
	if shortWaits.Load() != 3 || longWaits.Load() != 1 || p.rateRejectExhaustedLogs(ch) != 1 || !p.rateRejectPending(ch) {
		t.Fatalf("short=%d long=%d exhausted=%d pending=%v", shortWaits.Load(), longWaits.Load(), p.rateRejectExhaustedLogs(ch), p.rateRejectPending(ch))
	}
	close(releaseCooldown)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsContainSymbol(msgs, "AAA") || shortWaits.Load() != 4 || p.rateRejectAttempts(ch) != 1 {
		t.Fatalf("short=%d attempts=%d msgs=%+v", shortWaits.Load(), p.rateRejectAttempts(ch), msgs)
	}
}
