package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestUnsubRateRejectBatches_SkipsResolvedCandleAndReceivedTrade(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, _, ch := newRateRejectTestPool(t, wsURL)
	drainSubMsgsSentinel(t, ch, subCh)

	p.activityMu.Lock()
	p.lastEventAt["AAA"] = p.subscribedAt["AAA"].Add(time.Second)
	p.activityMu.Unlock()
	p.liveTrades.register("AAA", ch.channel)
	p.liveTrades.markReceived("AAA", ch.channel)

	p.liveMu.Lock()
	epoch := p.liveEpoch
	p.liveMu.Unlock()
	sentCandles, sentTrades, status := p.unsubRateRejectBatches(context.Background(), ch, epoch, []string{"AAA"}, []string{"AAA"})
	if status != "empty" || len(sentCandles) != 0 || len(sentTrades) != 0 {
		t.Fatalf("expected empty with no unsubs, got status=%s candles=%v trades=%v", status, sentCandles, sentTrades)
	}
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if subMsgsHasRemove(msgs, "AAA{=1m}", "Candle") || subMsgsHasRemove(msgs, "AAA", "Trade") {
		t.Fatalf("expected no Remove sent, got %+v", msgs)
	}
}
