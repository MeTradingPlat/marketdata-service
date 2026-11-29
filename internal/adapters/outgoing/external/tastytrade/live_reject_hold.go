package tastytrade

import (
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func (p *CandlePool) holdRateRejectSymbols(ch *pooledChannel, symbols []string) ([]string, func(), bool) {
	held := make([]string, 0, len(symbols))
	busy := false
	for _, sym := range symbols {
		if _, loaded := p.movingSymbols.LoadOrStore(sym, struct{}{}); loaded {
			busy = true
			continue
		}
		held = append(held, sym)
	}
	release := func() {
		for _, sym := range held {
			p.movingSymbols.Delete(sym)
		}
	}
	return p.filterRateRejectLiveSymbols(ch, held), release, busy
}

func (p *CandlePool) sendRateRejectCandleChunk(ch *pooledChannel, chunk []string, now time.Time, res *historySubReservation) (bool, error) {
	active, release, busy := p.holdRateRejectSymbols(ch, chunk)
	defer release()
	if len(active) == 0 {
		return busy, nil
	}
	froms := make(map[string]time.Time, len(active))
	for _, sym := range active {
		froms[sym] = p.resolveResume(sym, time.Time{}, now)
	}
	if err := ch.channel.subscribeHistoryBatch(active, domain.M1, froms); err != nil {
		return busy, err
	}
	res.commitAdds(len(active))
	return busy, nil
}

func (p *CandlePool) buildRateRejectTradeItems(ch *dxLinkChannel, active []string) ([]feedSubscriptionItem, []string) {
	items := make([]feedSubscriptionItem, 0, 2*len(active))
	claimed := make([]string, 0, len(active))
	for _, sym := range active {
		if !p.liveTrades.claimForRetry(sym, ch) {
			continue
		}
		claimed = append(claimed, sym)
		items = append(items, feedSubscriptionItem{Symbol: sym, Type: "Trade"}, feedSubscriptionItem{Symbol: sym, Type: "TradeETH"})
	}
	return items, claimed
}
