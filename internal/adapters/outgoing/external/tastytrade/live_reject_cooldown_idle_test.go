package tastytrade

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateReject_CaseM_RejectWithoutPendingAtMaxStartsSingleCooldown(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.rateReject.mu.Lock()
	p.rateReject.states = map[*pooledChannel]*rateRejectState{
		ch: {attempts: rateRejectMaxAttempts, lastRejectAt: now},
	}
	p.rateReject.mu.Unlock()
	inCooldown, releaseCooldown := make(chan struct{}), make(chan struct{})
	var once sync.Once
	var shortWaits, longWaits, active atomic.Int32
	p.setRateRejectClock(func() time.Time { return now }, func(_ context.Context, d time.Duration) error {
		if active.Add(1) != 1 {
			t.Error("concurrent rate reject goroutines detected")
		}
		defer active.Add(-1)
		if d == rateRejectResetAfter {
			longWaits.Add(1)
			once.Do(func() { close(inCooldown) })
			<-releaseCooldown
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
	p.handleChannelRateReject(pc, ch.channel.id)
	p.handleChannelRateReject(pc, ch.channel.id)
	if len(drainSubMsgsSentinel(t, ch, subCh)) != 0 || shortWaits.Load() != 0 || longWaits.Load() != 1 {
		t.Fatalf("expected cooldown only, short=%d long=%d", shortWaits.Load(), longWaits.Load())
	}
	close(releaseCooldown)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsContainSymbol(msgs, "AAA") || shortWaits.Load() != 1 || p.rateRejectAttempts(ch) != 1 {
		t.Fatalf("short=%d attempts=%d msgs=%+v", shortWaits.Load(), p.rateRejectAttempts(ch), msgs)
	}
}
