package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_QuotaErrorOnAddRetriesAndSucceeds(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	p.historyLimiter = newHistorySubLimiter(1000)
	p.rateReject.sendTimeout = 20 * time.Millisecond
	clk := &controlledRejectClock{
		onWait: func(idx int, _ time.Duration) error {
			if idx == 3 {
				msgs := drainSubMsgsSentinel(t, ch, subCh)
				if !subMsgsHasRemove(msgs, "AAA{=1m}", "Candle") {
					t.Errorf("expected Remove of AAA{=1m} before wait, got %+v", msgs)
				}
				p.historyLimiter.setQuota(1)
			}
			if idx == 4 {
				msgs := drainSubMsgsSentinel(t, ch, subCh)
				if subMsgsHasAdd(msgs, "AAA{=1m}", "Candle") {
					t.Errorf("expected no Add on quota_error pass, got %+v", msgs)
				}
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
		t.Fatalf("expected retry pass to restore AAA{=1m} after quota error, got %+v", msgs)
	}
	if waits := clk.snapshotWaits(); len(waits) < 5 {
		t.Fatalf("expected at least 5 waits proving retry pass after quota_error, got %d (%+v)", len(waits), waits)
	}
}
