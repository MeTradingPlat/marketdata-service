package tastytrade

import "github.com/rs/zerolog/log"

func (p *CandlePool) subscribeLiveDayVolumeAndRecord(ch *dxLinkChannel, symbol string) {
	ch.tradeMu.Lock()
	p.liveTrades.register(symbol, ch)
	err := ch.subscribeLiveDayVolume(symbol)
	if err != nil {
		p.liveTrades.forget(symbol, ch)
	}
	ch.tradeMu.Unlock()
	if err != nil {
		log.Warn().Err(err).Str("symbol", symbol).Msg("failed to subscribe live day volume (Trade/TradeETH), falling back to batch fetch")
		return
	}
	p.historyLimiter.recordChanges(2)
}
