package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestRateReject_PoolConstructorWiresRetry(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	factory, _ := newTestConnFactory(t, wsURL)
	p := NewCandlePoolWithChannels(factory, 1, 1)
	p.setRateRejectClock(time.Now, func(context.Context, time.Duration) error { return nil })

	if err := p.SubscribeLive(context.Background(), "AAA", time.Now(), func(domain.Candle) {}, nil); err != nil {
		t.Fatalf("SubscribeLive AAA: %v", err)
	}
	pc := p.allocator.connections[0]
	ch := pc.channels[0]
	drainSubMsgsSentinel(t, ch, subCh)

	pc.conn.handleError(context.Background(), inboundEnvelope{
		Type:    "ERROR",
		Error:   "BAD_ACTION",
		Channel: ch.channel.id,
		Message: "Your subscription rate is too high",
	})

	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsContainSymbol(msgs, "AAA{=1m}") {
		t.Fatalf("expected Candle resubscription for AAA, got %+v", msgs)
	}
}
