package tastytrade

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestRateReject_SymbolDroppedFromLiveDuringQuotaWaitIsNotResent(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	if err := p.SubscribeLive(context.Background(), "BBB", time.Now(), func(domain.Candle) {}, nil); err != nil {
		t.Fatalf("SubscribeLive BBB: %v", err)
	}
	drainSubMsgsSentinel(t, ch, subCh)

	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error { return nil })
	p.historyLimiter = newHistorySubLimiterWithClock(1, 60*time.Second, func() time.Time { return now })
	p.historyLimiter.recordChanges(1)

	p.handleChannelRateReject(pc, ch.channel.id)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		p.historyLimiter.mu.Lock()
		waiting := p.historyLimiter.notifyCh != nil
		p.historyLimiter.mu.Unlock()
		if waiting {
			break
		}
		runtime.Gosched()
	}

	p.liveMu.Lock()
	delete(p.liveSubs, "AAA")
	p.liveMu.Unlock()
	p.historyLimiter.setQuota(100)

	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if len(msgs) == 0 {
		t.Fatal("expected BBB resubscription messages")
	}
	for _, m := range msgs {
		for _, item := range m.Add {
			if item.Symbol == "AAA" || item.Symbol == "AAA{=1m}" {
				t.Fatalf("unexpected resubscription for dropped symbol AAA: %+v", item)
			}
		}
	}
}
