package tastytrade

import "github.com/MeTradingPlat/marketdata-service/internal/core/domain"

func (p *CandlePool) candlePending(sym string) bool {
	p.activityMu.Lock()
	lastEv, hasEv := p.lastEventAt[sym]
	subAt := p.subscribedAt[sym]
	p.activityMu.Unlock()
	return !hasEv || lastEv.IsZero() || lastEv.Before(subAt)
}

func (p *CandlePool) filterPendingCandles(candles []string) []string {
	out := make([]string, 0, len(candles))
	for _, sym := range candles {
		if p.candlePending(sym) {
			out = append(out, sym)
		}
	}
	return out
}

func (p *CandlePool) collectRateRejectTargets(ch *pooledChannel) ([]string, []string) {
	var candles, trades []string
	for _, sym := range p.filterRateRejectLiveSymbols(ch, ch.liveSymbols()) {
		needsCandle := p.candlePending(sym)
		if needsCandle {
			candles = append(candles, sym)
		}
		if needsCandle || !p.liveTrades.hasReceived(sym) {
			trades = append(trades, sym)
		}
	}
	return candles, trades
}

func (p *CandlePool) filterRateRejectLiveSymbols(ch *pooledChannel, symbols []string) []string {
	var out []string
	for _, sym := range symbols {
		if p.LiveSubscribed(sym) && p.hasLiveDispatch(sym) && channelHasKey(ch, candleKey(sym, domain.M1)) {
			out = append(out, sym)
		}
	}
	return out
}
