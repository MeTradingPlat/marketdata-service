package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestRateReject_HistoryOnlyChannelDoesNotSendOrConsumeAttempt(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	factory, _ := newTestConnFactory(t, wsURL)
	p := newTestPool()
	p.dispatch = make(map[string]dispatchEntry)
	p.allocator = newChannelAllocator(factory, p.wireChannel, p.handleConnectionReconnect, 1)
	p.allocator.onRateReject = p.handleChannelRateReject
	p.setRateRejectClock(time.Now, func(context.Context, time.Duration) error { return nil })

	ch, err := p.allocator.allocate(context.Background(), candleKey("HIST", domain.M1))
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	p.registerDispatch("HIST", domain.M1, "history-batch", func(rawCandleEvent) {})
	pc := p.allocator.connections[0]
	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if len(msgs) != 0 {
		t.Fatalf("expected 0 messages for history-only channel, got %d", len(msgs))
	}
	if got := p.rateRejectAttempts(ch); got != 0 {
		t.Fatalf("attempts = %d, want 0", got)
	}
}

func TestRateReject_MixedChannelResubscribesOnlyLiveSymbols(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	p.setRateRejectClock(time.Now, func(context.Context, time.Duration) error { return nil })
	if !ch.reserve(candleKey("HIST", domain.M1)) {
		t.Fatal("failed to reserve history key")
	}
	p.registerDispatch("HIST", domain.M1, "history-batch", func(rawCandleEvent) {})
	drainSubMsgsSentinel(t, ch, subCh)

	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if len(msgs) == 0 {
		t.Fatal("expected live symbol resubscription messages")
	}
	for _, m := range msgs {
		for _, item := range m.Add {
			if item.Symbol != "AAA" && item.Symbol != "AAA{=1m}" {
				t.Fatalf("unexpected non-live resubscription item: %+v", item)
			}
		}
	}
}
