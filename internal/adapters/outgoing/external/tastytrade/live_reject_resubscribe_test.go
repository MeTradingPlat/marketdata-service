package tastytrade

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestRateReject_ResubscribesMissingCandlesAndTradesInBatchesOf9(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	base := time.Now()
	p.setRateRejectClock(func() time.Time { return base }, func(context.Context, time.Duration) error { return nil })

	for i := 0; i < 11; i++ {
		sym := fmt.Sprintf("S%02d", i)
		if err := p.SubscribeLive(context.Background(), sym, base.Add(-2*time.Minute), func(domain.Candle) {}, nil); err != nil {
			t.Fatalf("SubscribeLive %s: %v", sym, err)
		}
	}
	drainSubMsgsSentinel(t, ch, subCh)

	p.noteLiveEvent("AAA", base.Add(time.Hour))
	p.liveTrades.markReceived("AAA", ch.channel)
	vol := 100.0
	p.liveDayVolumeMu.Lock()
	p.liveDayVolume["AAA"] = liveDayVolumeEntry{Regular: &vol}
	p.liveDayVolume["S00"] = liveDayVolumeEntry{Regular: &vol}
	p.liveDayVolumeMu.Unlock()
	p.noteLiveEvent("S01", base.Add(time.Hour))

	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)

	candleMsgs, tradeMsgs := splitSubMsgsByType(msgs)
	if len(candleMsgs) != 2 || len(candleMsgs[0].Add) != 9 || len(candleMsgs[1].Add) != 1 {
		t.Fatalf("candle batches = %d (%v), want 9 + 1", len(candleMsgs), candleMsgs)
	}
	wantFromTime := base.Add(-2 * time.Minute).UnixMilli()
	for _, msg := range candleMsgs {
		for _, item := range msg.Add {
			if item.FromTime == nil || *item.FromTime != wantFromTime {
				t.Fatalf("candle %s FromTime = %v, want %d", item.Symbol, item.FromTime, wantFromTime)
			}
		}
	}
	tradeCount := 0
	for _, m := range tradeMsgs {
		tradeCount += len(m.Add)
	}
	if tradeCount != 22 {
		t.Fatalf("trade items = %d, want 22 (11 symbols * 2; AAA skipped)", tradeCount)
	}
}
