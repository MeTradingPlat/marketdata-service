package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_SkipsTradeWhenDayVolumeReceived(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	p.setRateRejectClock(time.Now, func(context.Context, time.Duration) error { return nil })
	drainSubMsgsSentinel(t, ch, subCh)

	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your subscription rate is too high",
	})
	waitRateRejectIdle(t, p, ch)
	drainSubMsgsSentinel(t, ch, subCh)
	p.liveTrades.markReceived("AAA", ch.channel)

	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your subscription size for event type 'Candle' is too big",
	})
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsHasRemove(msgs, "AAA{=1m}", "Candle") || !subMsgsHasAdd(msgs, "AAA{=1m}", "Candle") {
		t.Fatalf("expected Candle Remove and Add, got %+v", msgs)
	}
	if subMsgsHasRemove(msgs, "AAA", "Trade") || subMsgsHasAdd(msgs, "AAA", "Trade") {
		t.Fatalf("expected no Trade Remove or Add when volume received, got %+v", msgs)
	}
}
