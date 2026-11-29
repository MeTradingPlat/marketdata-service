package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_IgnoredBeforeFirstRetryPassStarts(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	wait1Entered := make(chan struct{})
	wait1Release := make(chan struct{})
	clk := &controlledRejectClock{
		onWait: func(idx int, _ time.Duration) error {
			if idx == 1 {
				close(wait1Entered)
				<-wait1Release
			}
			return nil
		},
	}
	p.setRateRejectClock(time.Now, clk.wait)
	drainSubMsgsSentinel(t, ch, subCh)

	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your subscription rate is too high",
	})
	<-wait1Entered
	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your subscription size for event type 'Candle' is too big",
	})
	if p.rateReject.isReplace(ch) {
		close(wait1Release)
		t.Fatal("expected replace mode not to be enabled before first retry pass starts")
	}
	close(wait1Release)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if subMsgsHasRemove(msgs, "AAA{=1m}", "Candle") || subMsgsHasRemove(msgs, "AAA", "Trade") {
		t.Fatalf("expected first pass to send no Remove, got %+v", msgs)
	}
	if p.rateReject.isReplace(ch) {
		t.Fatal("expected replace mode to remain false")
	}
}
