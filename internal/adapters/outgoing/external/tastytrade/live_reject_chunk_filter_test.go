package tastytrade

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestRateReject_CaseQ_SymbolLeavingChannelBeforeLaterChunkNotSent(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, pc, ch := newRateRejectTestPool(t, wsURL)
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	syms := []string{"AAA"}
	for i := 2; i <= 10; i++ {
		sym := fmt.Sprintf("S%02d", i)
		syms = append(syms, sym)
		if err := p.SubscribeLive(context.Background(), sym, now, func(domain.Candle) {}, nil); err != nil {
			t.Fatalf("SubscribeLive %s: %v", sym, err)
		}
	}
	drainSubMsgsSentinel(t, ch, subCh)
	p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error { return nil })
	var dropped atomic.Value
	var chunks atomic.Int32
	p.setRateRejectChunkHook(func(chunk []string) {
		if chunks.Add(1) != 1 {
			return
		}
		inChunk := make(map[string]bool, len(chunk))
		for _, s := range chunk {
			inChunk[s] = true
		}
		for _, s := range syms {
			if !inChunk[s] {
				dropped.Store(s)
				ch.release(candleKey(s, "M1"))
				return
			}
		}
	})

	p.handleChannelRateReject(pc, ch.channel.id)
	waitRateRejectIdle(t, p, ch)
	msgs := drainSubMsgsSentinel(t, ch, subCh)
	droppedSym, _ := dropped.Load().(string)
	if droppedSym == "" || subMsgsContainSymbol(msgs, droppedSym) {
		t.Fatalf("dropped symbol %q should not be sent, msgs=%+v", droppedSym, msgs)
	}
	otherSym := "AAA"
	if droppedSym == "AAA" {
		otherSym = "S02"
	}
	if !subMsgsContainSymbol(msgs, otherSym) {
		t.Fatalf("expected remaining symbols to be sent, msgs=%+v", msgs)
	}
}
