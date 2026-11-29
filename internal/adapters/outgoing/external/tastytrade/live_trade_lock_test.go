package tastytrade

import (
	"testing"
	"time"
)

func TestTradeMu_UnsubscribeTradeChunkWaitsAndSkipsRegistered(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, _, ch := newRateRejectTestPool(t, wsURL)
	drainSubMsgsSentinel(t, ch, subCh)

	ch.channel.tradeMu.Lock()
	done := make(chan struct{})
	go func() {
		p.unsubscribeTradeChunk(ch, []string{"BBB"}, nil)
		close(done)
	}()
	select {
	case <-done:
		ch.channel.tradeMu.Unlock()
		t.Fatal("expected unsubscribeTradeChunk to block while tradeMu is held")
	case <-time.After(100 * time.Millisecond):
	}
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		ch.channel.tradeMu.Unlock()
		t.Fatalf("expected no send while tradeMu held, got %+v", msgs)
	}
	p.liveTrades.register("BBB", ch.channel)
	ch.channel.tradeMu.Unlock()
	<-done
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if subMsgsHasRemove(msgs, "BBB", "Trade") {
		t.Fatalf("expected no Trade Remove for registered BBB, got %+v", msgs)
	}
}
