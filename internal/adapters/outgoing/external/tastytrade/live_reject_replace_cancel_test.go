package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_CanceledDuringSecondWaitSkipsAdd(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	clk := &controlledRejectClock{
		onWait: func(idx int, _ time.Duration) error {
			if idx == 3 {
				p.liveMu.Lock()
				p.liveEpoch++
				p.liveMu.Unlock()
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
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsHasRemove(msgs, "AAA{=1m}", "Candle") {
		t.Fatalf("expected Remove before epoch change, got %+v", msgs)
	}
	if subMsgsHasAdd(msgs, "AAA{=1m}", "Candle") || subMsgsHasAdd(msgs, "AAA", "Trade") {
		t.Fatalf("expected no Add after epoch change during second wait, got %+v", msgs)
	}
}
