package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_MovingSymbolMarksPassFailed(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	clk := &controlledRejectClock{
		onWait: func(idx int, _ time.Duration) error {
			if idx == 2 {
				p.movingSymbols.Store("AAA", struct{}{})
			}
			if idx == 3 {
				p.movingSymbols.Delete("AAA")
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
	if len(clk.snapshotWaits()) < 3 {
		t.Fatalf("expected failed busy pass to trigger retry pass, got waits %+v", clk.snapshotWaits())
	}
	if !subMsgsHasAdd(msgs, "AAA{=1m}", "Candle") {
		t.Fatalf("expected retry pass to restore AAA{=1m} after move finished, got %+v", msgs)
	}
}
