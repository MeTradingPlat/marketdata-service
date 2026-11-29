package tastytrade

import (
	"context"
	"testing"
)

func TestLiveTradeRegistry_CaseK_RetrySkipsSymbolMovedToOtherChannel(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, _, ch1 := newRateRejectTestPool(t, wsURL)
	drainSubMsgsSentinel(t, ch1, subCh)

	ch2 := &dxLinkChannel{id: 99}
	p.liveTrades.register("AAA", ch2)

	res := p.sendRateRejectBatches(context.Background(), ch1, 0, nil, []string{"AAA"})
	if res != "ok" {
		t.Fatalf("sendRateRejectBatches = %s, want ok", res)
	}
	if msgs := drainSubMsgsSentinel(t, ch1, subCh); len(msgs) != 0 {
		t.Fatalf("expected no Trade send when symbol moved, got %+v", msgs)
	}
	if !p.liveTrades.isChannel("AAA", ch2) {
		t.Fatal("expected liveTrades to keep ch2")
	}
}
