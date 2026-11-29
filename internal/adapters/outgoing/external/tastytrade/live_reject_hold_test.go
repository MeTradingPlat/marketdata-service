package tastytrade

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestRateReject_CaseP_HeldSymbolSkippedThenRetriedAndReleased(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	if err := p.SubscribeLive(context.Background(), "BBB", now, func(domain.Candle) {}, nil); err != nil {
		t.Fatalf("SubscribeLive BBB: %v", err)
	}
	drainSubMsgsSentinel(t, ch, subCh)
	p.movingSymbols.Store("AAA", struct{}{})
	inPass2, releasePass2 := make(chan struct{}), make(chan struct{})
	var waits atomic.Int32
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error {
		if waits.Add(1) == 2 {
			close(inPass2)
			<-releasePass2
		}
		return nil
	})

	p.handleChannelRateReject(pc, ch.channel.id)
	select {
	case <-inPass2:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for pass 2")
	}
	pass1Msgs := drainSubMsgsSentinel(t, ch, subCh)
	if subMsgsContainSymbol(pass1Msgs, "AAA") || !subMsgsContainSymbol(pass1Msgs, "BBB") {
		t.Fatalf("pass 1 should send BBB only, got %+v", pass1Msgs)
	}
	p.movingSymbols.Delete("AAA")
	close(releasePass2)
	waitRateRejectIdle(t, p, ch)
	pass2Msgs := drainSubMsgsSentinel(t, ch, subCh)
	if !subMsgsContainSymbol(pass2Msgs, "AAA") || p.rateRejectAttempts(ch) != 2 {
		t.Fatalf("pass 2 should send AAA, attempts=%d msgs=%+v", p.rateRejectAttempts(ch), pass2Msgs)
	}
	if _, ok := p.movingSymbols.Load("AAA"); ok {
		t.Fatal("AAA still held in movingSymbols")
	}
	if _, ok := p.movingSymbols.Load("BBB"); ok {
		t.Fatal("BBB still held in movingSymbols")
	}
}
