package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_ReplaceKeepsSymbolPendingOnQuotaFailure(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	p.historyLimiter = newHistorySubLimiter(1000)
	p.rateReject.sendTimeout = 20 * time.Millisecond
	clk := &controlledRejectClock{
		onWait: func(idx int, _ time.Duration) error {
			if idx == 3 {
				time.Sleep(20 * time.Millisecond)
				p.activityMu.Lock()
				p.lastEventAt["AAA"] = time.Now()
				p.activityMu.Unlock()
				time.Sleep(20 * time.Millisecond)
				p.historyLimiter.setQuota(1)
			}
			if idx == 4 {
				p.setRateRejectSendTimeout(0)
				p.historyLimiter.setQuota(1000)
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
	if !subMsgsHasAdd(msgs, "AAA{=1m}", "Candle") {
		t.Fatalf("expected subsequent pass to re-add AAA{=1m} after quota_error, got %+v", msgs)
	}
}
