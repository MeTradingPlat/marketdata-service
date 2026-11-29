package tastytrade

import "context"

func (p *CandlePool) unsubRateRejectChunks(ctx context.Context, ch *pooledChannel, epoch uint64, symbols []string, res *historySubReservation, sendFn func([]string) error) ([]string, bool, error) {
	var sent []string
	anyBusy := false
	for i := 0; i < len(symbols); i += rateRejectMaxCandleBatch {
		if p.isRateRejectAborted(ctx, ch, epoch) {
			return sent, anyBusy, context.Canceled
		}
		chunk := symbols[i:min(i+rateRejectMaxCandleBatch, len(symbols))]
		active, release, busy := p.holdRateRejectSymbols(ch, chunk)
		if busy {
			anyBusy = true
		}
		var err error
		if len(active) > 0 {
			err = sendFn(active)
		}
		release()
		if err != nil {
			return sent, anyBusy, err
		}
		if len(active) > 0 {
			res.commitAdds(2 * len(active))
			sent = append(sent, active...)
		}
	}
	return sent, anyBusy, nil
}

func (p *CandlePool) unsubRateRejectTradeChunk(ch *pooledChannel, active []string) error {
	ch.channel.tradeMu.Lock()
	defer ch.channel.tradeMu.Unlock()
	if err := ch.channel.unsubscribeLiveDayVolumeBatch(active); err != nil {
		return err
	}
	for _, sym := range active {
		p.liveTrades.forget(sym, ch.channel)
	}
	return nil
}
