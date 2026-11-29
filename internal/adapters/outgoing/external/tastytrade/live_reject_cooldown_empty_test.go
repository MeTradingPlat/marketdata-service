package tastytrade

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateReject_CaseO_CooldownWithNoTargetsFinishesIdle(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.rateReject.mu.Lock()
	p.rateReject.states = map[*pooledChannel]*rateRejectState{ch: {attempts: rateRejectMaxAttempts, lastRejectAt: now}}
	p.rateReject.mu.Unlock()
	var longWaits atomic.Int32
	p.setRateRejectClock(func() time.Time { return now }, func(_ context.Context, d time.Duration) error {
		if d == rateRejectResetAfter {
			longWaits.Add(1)
		}
		return nil
	})
	p.activityMu.Lock()
	p.lastEventAt["AAA"] = p.subscribedAt["AAA"].Add(time.Second)
	p.activityMu.Unlock()
	p.liveTrades.markReceived("AAA", ch.channel)
	drainSubMsgsSentinel(t, ch, subCh)

	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	if longWaits.Load() != 1 || len(drainSubMsgsSentinel(t, ch, subCh)) != 0 {
		t.Fatalf("expected 1 cooldown and 0 sends, longWaits=%d", longWaits.Load())
	}
}
