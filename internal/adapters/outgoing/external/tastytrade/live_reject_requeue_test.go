package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestRateReject_CaseF_RejectDuringQuotaWaitTriggersSecondPass(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error { return nil })
	p.historyLimiter = newHistorySubLimiterWithClock(20, 60*time.Second, func() time.Time { return now })
	hold, err := p.historyLimiter.acquireChanges(context.Background(), 18)
	if err != nil {
		t.Fatalf("acquireChanges hold: %v", err)
	}
	drainSubMsgsSentinel(t, ch, subCh)

	p.handleChannelRateReject(pc, ch.channel.id)
	waitForLimiterWaiter(t, p.historyLimiter)
	if err := p.SubscribeLive(context.Background(), "BBB", now, func(domain.Candle) {}, nil); err != nil {
		t.Fatalf("SubscribeLive BBB: %v", err)
	}
	drainSubMsgsSentinel(t, ch, subCh)
	p.handleChannelRateReject(pc, ch.channel.id)
	hold.release()

	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsContainSymbol(msgs, "BBB") || p.rateRejectAttempts(ch) != 2 {
		t.Fatalf("expected BBB in second pass, attempts=%d msgs=%+v", p.rateRejectAttempts(ch), msgs)
	}
}
