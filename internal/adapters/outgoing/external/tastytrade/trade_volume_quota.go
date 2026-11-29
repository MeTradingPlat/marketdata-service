package tastytrade

import (
	"context"

	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
)

func (p *CandlePool) acquireVolumeQuota(ctx context.Context, symbols int) (*historySubReservation, bool) {
	if out.IsFastFetch(ctx) || p.historyLimiter == nil {
		return nil, true
	}
	res, err := p.historyLimiter.acquireChanges(ctx, 2*symbols)
	if err != nil {
		return nil, false
	}
	return res, true
}

func (p *CandlePool) commitOrRecordSubChanges(res *historySubReservation, count int) {
	if count <= 0 {
		return
	}
	if res != nil {
		res.commitAdds(count)
		return
	}
	p.historyLimiter.recordChanges(count)
}

func batchTradeListener(symbols []string, onTrade func(rawTradeEvent)) func(rawTradeEvent) {
	allowed := make(map[string]struct{}, len(symbols))
	for _, symbol := range symbols {
		allowed[symbol] = struct{}{}
	}
	return func(ev rawTradeEvent) {
		if _, ok := allowed[ev.Symbol]; ok {
			onTrade(ev)
		}
	}
}

func (p *CandlePool) unsubscribeTradeChunk(ch *pooledChannel, symbols []string, res *historySubReservation) {
	ch.channel.tradeMu.Lock()
	var toRemove []string
	for _, symbol := range symbols {
		if !p.liveTrades.isChannel(symbol, ch.channel) {
			toRemove = append(toRemove, symbol)
		}
	}
	var err error
	if len(toRemove) > 0 {
		err = ch.channel.unsubscribeTrade(toRemove)
	}
	ch.channel.tradeMu.Unlock()
	if len(toRemove) > 0 && err == nil {
		p.commitOrRecordSubChanges(res, len(toRemove))
	}
}
