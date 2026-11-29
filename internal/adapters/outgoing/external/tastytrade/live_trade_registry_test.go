package tastytrade

import "testing"

func TestHandleWiredTradeVolume_RequiresDayVolume(t *testing.T) {
	p := newTestPool()
	ch := newDxLinkChannel(1, nil)
	p.liveTrades.register("AAA", ch)

	p.handleWiredTradeVolume(ch, rawTradeEvent{Symbol: "AAA"})
	if p.liveTrades.hasReceived("AAA") {
		t.Fatal("expected hasReceived to be false when DayVolume is nil")
	}

	p.handleWiredTradeVolume(ch, rawTradeEvent{Symbol: "AAA", DayVolume: f(100)})
	if !p.liveTrades.hasReceived("AAA") {
		t.Fatal("expected hasReceived to be true after Trade with DayVolume")
	}
}

func TestLiveTradeRegistry_RetiredChannelIsNotReceived(t *testing.T) {
	var reg liveTradeRegistry
	ch := newDxLinkChannel(1, nil)
	reg.register("AAA", ch)
	reg.markReceived("AAA", ch)
	if !reg.hasReceived("AAA") {
		t.Fatal("expected hasReceived to be true before channel is retired")
	}

	ch.retired.Store(true)
	if reg.hasReceived("AAA") {
		t.Fatal("expected hasReceived to be false when registered channel is retired")
	}
}

func TestRecycleChannel_ForgetsLiveTrades(t *testing.T) {
	wsURL, _ := startRateRejectFakeServer(t)
	p, _, ch := newRateRejectTestPool(t, wsURL)
	p.liveTrades.markReceived("AAA", ch.channel)
	if !p.liveTrades.hasReceived("AAA") {
		t.Fatal("expected hasReceived to be true before recycleChannel")
	}

	if !p.recycleChannel(ch) {
		t.Fatal("expected recycleChannel to return true")
	}
	if p.liveTrades.hasReceived("AAA") || p.liveTrades.isChannel("AAA", ch.channel) {
		t.Fatal("expected recycleChannel to forget live trade entry for AAA")
	}
}
