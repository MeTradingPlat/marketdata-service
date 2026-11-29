package tastytrade

import "context"

func (p *CandlePool) sendRateRejectCandles(ctx context.Context, ch *pooledChannel, epoch uint64, candles []string, res *historySubReservation) (bool, error) {
	now := p.rateReject.now()
	anyBusy := false
	for i := 0; i < len(candles); i += rateRejectMaxCandleBatch {
		if p.isRateRejectAborted(ctx, ch, epoch) {
			return anyBusy, context.Canceled
		}
		chunk := candles[i:min(i+rateRejectMaxCandleBatch, len(candles))]
		busy, err := p.sendRateRejectCandleChunk(ch, chunk, now, res)
		if busy {
			anyBusy = true
		}
		if err != nil {
			return anyBusy, err
		}
		p.rateReject.notifyChunk(chunk)
	}
	return anyBusy, nil
}

func (p *CandlePool) sendRateRejectTrades(ctx context.Context, ch *pooledChannel, epoch uint64, trades []string, res *historySubReservation) (bool, error) {
	if len(trades) == 0 {
		return false, nil
	}
	if p.isRateRejectAborted(ctx, ch, epoch) {
		return false, context.Canceled
	}
	active, release, busy := p.holdRateRejectSymbols(ch, trades)
	defer release()
	if len(active) == 0 {
		return busy, nil
	}
	ch.channel.tradeMu.Lock()
	items, claimed := p.buildRateRejectTradeItems(ch.channel, active)
	if len(items) == 0 {
		ch.channel.tradeMu.Unlock()
		return busy, nil
	}
	err := ch.channel.client.send(feedSubscriptionMessage{Type: "FEED_SUBSCRIPTION", Channel: ch.channel.id, Add: items})
	if err != nil {
		for _, sym := range claimed {
			p.liveTrades.forget(sym, ch.channel)
		}
		ch.channel.tradeMu.Unlock()
		return busy, err
	}
	ch.channel.tradeMu.Unlock()
	res.commitAdds(len(items))
	return busy, nil
}
