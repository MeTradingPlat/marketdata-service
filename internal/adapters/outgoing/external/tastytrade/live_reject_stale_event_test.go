package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestRateReject_StaleLiveEventResubscribesCandle(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	base := time.Now()
	p.setRateRejectClock(func() time.Time { return base }, func(context.Context, time.Duration) error { return nil })
	drainSubMsgsSentinel(t, ch, subCh)

	p.noteLiveEvent("AAA", base.Add(-time.Hour))
	p.liveTrades.markReceived("AAA", ch.channel)

	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)

	if !subMsgsContainSymbol(msgs, "AAA{=1m}") {
		t.Fatalf("expected Candle resubscription for AAA with stale live event, got %+v", msgs)
	}
}
