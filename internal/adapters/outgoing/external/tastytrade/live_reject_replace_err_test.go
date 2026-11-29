package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestSizeReject_UnsubSendErrorReturnsErrorWhenActive(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	p.setRateRejectClock(time.Now, func(context.Context, time.Duration) error { return nil })
	drainSubMsgsSentinel(t, ch, subCh)

	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type: "ERROR", Error: "BAD_ACTION", Channel: ch.channel.id, Message: "Your subscription rate is too high",
	})
	waitRateRejectIdle(t, p, ch)
	drainSubMsgsSentinel(t, ch, subCh)

	ch.channel.client = &DxLinkConn{}
	p.rateReject.markSizeReject(ch)
	status := p.runRateRejectReplace(ch, p.liveEpoch, []string{"AAA"}, []string{"AAA"})
	if status != "error" {
		t.Fatalf("expected error status on closed conn while channel/epoch active, got %q", status)
	}
	ch.channel.retired.Store(true)
	if got := p.abortedReplaceStatus(ch, p.liveEpoch); got != "canceled" {
		t.Fatalf("expected canceled when channel retired, got %q", got)
	}
}
