package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestRateReject_CaseN_CooldownAbortFreesPendingWithoutSend(t *testing.T) {
	for _, mode := range []string{"retired", "stopping", "wait_error"} {
		t.Run(mode, func(t *testing.T) {
			wsURL, subCh := startRateRejectFakeServer(t)
			p, pc, ch := newRateRejectTestPool(t, wsURL)
			now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
			p.rateReject.mu.Lock()
			p.rateReject.states = map[*pooledChannel]*rateRejectState{ch: {attempts: rateRejectMaxAttempts, lastRejectAt: now}}
			p.rateReject.mu.Unlock()
			inCooldown, gate := make(chan struct{}), make(chan struct{})
			var waitErr error
			p.setRateRejectClock(func() time.Time { return now }, func(_ context.Context, d time.Duration) error {
				if d == rateRejectResetAfter {
					close(inCooldown)
					<-gate
					return waitErr
				}
				return nil
			})
			drainSubMsgsSentinel(t, ch, subCh)
			p.handleChannelRateReject(pc, ch.channel.id)
			select {
			case <-inCooldown:
			case <-time.After(2 * time.Second):
				t.Fatal("timed out waiting for cooldown")
			}
			switch mode {
			case "retired":
				ch.channel.retired.Store(true)
			case "stopping":
				p.liveMu.Lock()
				p.liveStopping++
				p.liveMu.Unlock()
			case "wait_error":
				waitErr = context.Canceled
			}
			close(gate)
			waitRateRejectIdle(t, p, ch)
			if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
				t.Fatalf("expected 0 sends on %s, got %d", mode, len(msgs))
			}
		})
	}
}
