package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestHealSilentSymbols_DoesNotMoveChannel(t *testing.T) {
	wsURL := startFakeDxLinkServer(t)
	factory, _ := newTestConnFactory(t, wsURL)
	p := newTestPool()
	p.dispatch = make(map[string]dispatchEntry)
	p.allocator = newChannelAllocator(factory, p.wireChannel, p.handleConnectionReconnect, 2)
	p.SetMaxChannelsPerConn(2)

	ctx := context.Background()
	if err := p.SubscribeLive(ctx, "NVDA", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive NVDA: %v", err)
	}
	if err := p.SubscribeLive(ctx, "ILLQ", time.Now(), func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
		t.Fatalf("SubscribeLive ILLQ: %v", err)
	}
	oldCh := p.liveChannelFor("NVDA")

	now := time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC)
	p.lastLiveEventAtUnixNano.Store(time.Now().Add(-time.Second).UnixNano())
	p.noteNewBar("NVDA", now.Add(-6*time.Minute), now.Add(-6*time.Minute))
	p.noteTrade("NVDA", now.Add(-1*time.Minute))
	p.noteNewBar("ILLQ", now.Add(-6*time.Minute), now.Add(-6*time.Minute))

	if got := p.HealSilentSymbols(ctx, time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC), 100); got != 0 {
		t.Fatalf("expected 0 outside regular session, got %d", got)
	}
	if got := p.HealSilentSymbols(ctx, now, 100); got != 0 {
		t.Fatalf("expected 0 healed symbols, got %d", got)
	}
	if got := p.liveChannelFor("NVDA"); got != oldCh {
		t.Fatal("expected NVDA to stay on original channel")
	}
	if got := p.liveChannelFor("ILLQ"); got != oldCh {
		t.Fatal("expected ILLQ to stay on original channel")
	}
}

func TestHealSilentSymbols_RestoresMissingDispatch(t *testing.T) {
	wsURL := startFakeDxLinkServer(t)
	factory, _ := newTestConnFactory(t, wsURL)
	p := newTestPool()
	p.dispatch = make(map[string]dispatchEntry)
	p.liveDayVolume = make(map[string]liveDayVolumeEntry)
	p.allocator = newChannelAllocator(factory, p.wireChannel, p.handleConnectionReconnect, 2)
	p.SetMaxChannelsPerConn(2)

	ctx := context.Background()
	now := time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC)
	p.lastLiveEventAtUnixNano.Store(time.Now().Add(-time.Second).UnixNano())
	for _, sym := range []string{"NODISP", "WITHDISP"} {
		if err := p.SubscribeLive(ctx, sym, now, func(domain.Candle) {}, func(domain.Candle) {}); err != nil {
			t.Fatalf("SubscribeLive %s: %v", sym, err)
		}
		p.noteNewBar(sym, now.Add(-6*time.Minute), now.Add(-6*time.Minute))
		p.noteTrade(sym, now.Add(-1*time.Minute))
	}
	lowVol, highVol := 100.0, 1000.0
	p.liveDayVolume["NODISP"] = liveDayVolumeEntry{Regular: &lowVol}
	p.liveDayVolume["WITHDISP"] = liveDayVolumeEntry{Regular: &highVol}

	chNoDisp := p.liveChannelFor("NODISP")
	chWithDisp := p.liveChannelFor("WITHDISP")

	p.dispatchMu.Lock()
	delete(p.dispatch, candleKey("NODISP", domain.M1))
	p.dispatchMu.Unlock()

	if got := p.HealSilentSymbols(ctx, now, 1); got != 1 {
		t.Fatalf("expected 1 healed symbol, got %d", got)
	}
	if !p.hasLiveDispatch("NODISP") {
		t.Fatal("expected NODISP dispatch to be restored")
	}
	if p.liveChannelFor("NODISP") != chNoDisp {
		t.Fatal("expected NODISP to stay on original channel")
	}
	if p.liveChannelFor("WITHDISP") != chWithDisp {
		t.Fatal("expected WITHDISP to stay on original channel")
	}
}
