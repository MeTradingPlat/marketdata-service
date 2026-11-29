package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestRateReject_GuardsNoLiveRetiredStoppingBeforeAndAfterWait(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error { return nil })
	drainSubMsgsSentinel(t, ch, subCh)

	if p.rateRejectPending(ch) {
		t.Fatal("expected pending false before phase 1")
	}
	ch.release(candleKey("AAA", "M1"))
	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		t.Fatalf("expected no send when channel has no live symbols, got %d", len(msgs))
	}

	if p.rateRejectPending(ch) {
		t.Fatal("expected pending false before phase 2")
	}
	ch.occupy(candleKey("AAA", "M1"))
	gate := make(chan struct{})
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error { <-gate; return nil })
	p.handleChannelRateReject(pc, ch.channel.id)
	ch.channel.retired.Store(true)
	close(gate)
	waitRateRejectIdle(t, p, ch)
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		t.Fatalf("expected no send when retired during wait, got %d", len(msgs))
	}

	if p.rateRejectPending(ch) {
		t.Fatal("expected pending false before phase 3")
	}
	ch.channel.retired.Store(false)
	gate2 := make(chan struct{})
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error { <-gate2; return nil })
	p.handleChannelRateReject(pc, ch.channel.id)
	if !p.rateRejectPending(ch) {
		t.Fatal("expected retry to start before stopping")
	}
	p.liveMu.Lock()
	p.liveStopping++
	p.liveMu.Unlock()
	close(gate2)
	waitRateRejectIdle(t, p, ch)
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		t.Fatalf("expected no send when stopping during wait, got %d", len(msgs))
	}
}
