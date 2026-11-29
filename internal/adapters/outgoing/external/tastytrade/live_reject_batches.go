package tastytrade

import "context"

const rateRejectMaxCandleBatch = 9

func (p *CandlePool) isRateRejectAborted(ctx context.Context, ch *pooledChannel, epoch uint64) bool {
	return ctx.Err() != nil || ch.isRetired() || !p.isLiveEpochActive(epoch)
}

func (p *CandlePool) sendRateRejectBatches(ctx context.Context, ch *pooledChannel, epoch uint64, candles, trades []string) string {
	res, err := p.historyLimiter.acquireChanges(ctx, len(candles)+2*len(trades))
	if err != nil {
		p.logRateRejectQuotaFailed(ch, epoch, "add_quota", candles, trades, err)
		return "quota_error"
	}
	defer res.release()
	if p.isRateRejectAborted(ctx, ch, epoch) {
		return "canceled"
	}
	candles, trades = p.filterRateRejectLiveSymbols(ch, candles), p.filterRateRejectLiveSymbols(ch, trades)
	if len(candles) == 0 && len(trades) == 0 {
		return "empty"
	}
	candleBusy, err := p.sendRateRejectCandles(ctx, ch, epoch, candles, res)
	if err != nil {
		p.logRateRejectStepFailed(ch, epoch, "add_candles", candles, err)
		return "error"
	}
	tradeBusy, err := p.sendRateRejectTrades(ctx, ch, epoch, trades, res)
	if err != nil {
		p.logRateRejectStepFailed(ch, epoch, "add_trades", trades, err)
		return "error"
	}
	if candleBusy || tradeBusy {
		return "busy"
	}
	return "ok"
}
