package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestTradeMu_SubscribeLiveDayVolumeAndRetryWaitForLock(t *testing.T) {
	wsURL, subCh := startRateRejectFakeServer(t)
	p, _, ch := newRateRejectTestPool(t, wsURL)
	drainSubMsgsSentinel(t, ch, subCh)

	ch.channel.tradeMu.Lock()
	doneSub := make(chan struct{})
	go func() {
		p.subscribeLiveDayVolumeAndRecord(ch.channel, "BBB")
		close(doneSub)
	}()
	select {
	case <-doneSub:
		ch.channel.tradeMu.Unlock()
		t.Fatal("expected subscribeLiveDayVolumeAndRecord to block while tradeMu is held")
	case <-time.After(100 * time.Millisecond):
	}
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		ch.channel.tradeMu.Unlock()
		t.Fatalf("expected no send while tradeMu held for subscribeLiveDayVolume, got %+v", msgs)
	}
	ch.channel.tradeMu.Unlock()
	<-doneSub
	if msgs := drainSubMsgsSentinel(t, ch, subCh); !subMsgsHasAdd(msgs, "BBB", "Trade") {
		t.Fatalf("expected Trade Add for BBB after unlock, got %+v", msgs)
	}

	res, _ := p.historyLimiter.acquireChanges(context.Background(), 2)
	defer res.release()
	ch.channel.tradeMu.Lock()
	doneRetry := make(chan struct{})
	go func() {
		_, _ = p.sendRateRejectTrades(context.Background(), ch, p.liveEpoch, []string{"AAA"}, res)
		close(doneRetry)
	}()
	select {
	case <-doneRetry:
		ch.channel.tradeMu.Unlock()
		t.Fatal("expected sendRateRejectTrades to block while tradeMu is held")
	case <-time.After(100 * time.Millisecond):
	}
	if msgs := drainSubMsgsSentinel(t, ch, subCh); len(msgs) != 0 {
		ch.channel.tradeMu.Unlock()
		t.Fatalf("expected no send while tradeMu held for sendRateRejectTrades, got %+v", msgs)
	}
	ch.channel.tradeMu.Unlock()
	<-doneRetry
	if msgs := drainSubMsgsSentinel(t, ch, subCh); !subMsgsHasAdd(msgs, "AAA", "Trade") {
		t.Fatalf("expected Trade Add for AAA after unlock, got %+v", msgs)
	}
}
