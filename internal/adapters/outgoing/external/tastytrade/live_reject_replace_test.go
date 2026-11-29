package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestSizeReject_ReplaceUnsubscribesWaits30sThenResubscribes(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	wait2Entered := make(chan struct{})
	wait2Release := make(chan struct{})
	clk := &controlledRejectClock{
		onWait: func(idx int, _ time.Duration) error {
			if idx == 3 {
				close(wait2Entered)
				<-wait2Release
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
	<-wait2Entered
	msgsBefore := drainSubMsgsSentinel(t, ch, subCh)
	normSym, _ := candleSymbolNormalized("AAA", domain.M1)
	if !subMsgsHasRemove(msgsBefore, "AAA{=1m}", "Candle") || !subMsgsHasRemove(msgsBefore, normSym, "Candle") {
		t.Fatalf("expected both Candle Remove forms before 30s wait, got %+v", msgsBefore)
	}
	if !subMsgsHasRemove(msgsBefore, "AAA", "Trade") || !subMsgsHasRemove(msgsBefore, "AAA", "TradeETH") {
		t.Fatalf("expected Trade/TradeETH Remove before 30s wait, got %+v", msgsBefore)
	}
	if subMsgsHasAdd(msgsBefore, "AAA{=1m}", "Candle") || subMsgsHasAdd(msgsBefore, "AAA", "Trade") {
		t.Fatalf("expected no Add before 30s wait, got %+v", msgsBefore)
	}
	close(wait2Release)
	waitRateRejectIdle(t, p, ch)
	msgsAfter := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsHasAdd(msgsAfter, "AAA{=1m}", "Candle") || !subMsgsHasAdd(msgsAfter, "AAA", "Trade") || !subMsgsHasAdd(msgsAfter, "AAA", "TradeETH") {
		t.Fatalf("expected Candle and Trade/TradeETH Add after 30s wait, got %+v", msgsAfter)
	}
	waits := clk.snapshotWaits()
	if len(waits) != 3 || waits[2] != rateRejectRetryDelay {
		t.Fatalf("expected 30s second wait, got %+v", waits)
	}
}
