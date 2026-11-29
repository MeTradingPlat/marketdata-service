package tastytrade

import (
	"testing"
	"time"
)

func TestTradeMu_UnsubRateRejectTradeChunkWaitsForLock(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, _, ch := newRateRejectTestPool(t, wsURL)
	drainSubMsgsSentinel(t, ch, subCh)

	ch.channel.tradeMu.Lock()
	done := make(chan error, 1)
	go func() {
		done <- p.unsubRateRejectTradeChunk(ch, []string{"AAA"})
	}()
	select {
	case <-done:
		ch.channel.tradeMu.Unlock()
		t.Fatal("expected unsubRateRejectTradeChunk to block while tradeMu is held")
	case <-time.After(100 * time.Millisecond):
	}
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		ch.channel.tradeMu.Unlock()
		t.Fatalf("expected no send while tradeMu held, got %+v", msgs)
	}
	ch.channel.tradeMu.Unlock()
	if err := <-done; err != nil {
		t.Fatalf("unsubRateRejectTradeChunk: %v", err)
	}
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsHasRemove(msgs, "AAA", "Trade") || !subMsgsHasRemove(msgs, "AAA", "TradeETH") {
		t.Fatalf("expected Trade/TradeETH Remove after unlock, got %+v", msgs)
	}
}
