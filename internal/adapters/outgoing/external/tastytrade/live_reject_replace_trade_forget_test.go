package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_ReplaceUnsubForgetsTradeBeforeWait(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	marked := false
	gotReceived := true
	clk := &controlledRejectClock{
		onWait: func(idx int, _ time.Duration) error {
			if idx == 3 {
				p.liveTrades.markReceived("AAA", ch.channel)
				gotReceived = p.liveTrades.hasReceived("AAA")
				marked = true
			}
			return nil
		},
	}
	p.setRateRejectClock(time.Now, clk.wait)
	drainSubMsgsSentinel(t, ch, subCh)

	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your subscription rate is too high",
	})
	waitRateRejectIdle(t, p, ch)
	drainSubMsgsSentinel(t, ch, subCh)

	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your subscription size for event type 'Candle' is too big",
	})
	waitRateRejectIdle(t, p, ch)
	if !marked {
		t.Fatal("expected second wait hook to run")
	}
	if gotReceived {
		t.Fatal("expected markReceived during second wait to leave hasReceived false")
	}
}
