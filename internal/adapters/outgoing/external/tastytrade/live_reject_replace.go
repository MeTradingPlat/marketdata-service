package tastytrade

import "context"

func (p *CandlePool) runRateRejectReplace(ch *pooledChannel, epoch uint64, candles, trades []string) string {
	trades = p.filterUnreceivedTrades(trades)
	if len(candles) == 0 && len(trades) == 0 {
		return "empty"
	}
	sendLimit := p.rateReject.sendLimit()
	unsubCtx, unsubCancel := context.WithTimeout(context.Background(), sendLimit)
	defer unsubCancel()
	sentCandles, sentTrades, unsubStatus := p.unsubRateRejectBatches(unsubCtx, ch, epoch, candles, trades)
	if len(sentCandles) == 0 && len(sentTrades) == 0 {
		if unsubStatus == "ok" {
			return "empty"
		}
		return unsubStatus
	}
	waitCtx, waitCancel := context.WithTimeout(context.Background(), rateRejectRetryDelay+sendLimit)
	defer waitCancel()
	if err := p.rateReject.wait(waitCtx, rateRejectRetryDelay); err != nil {
		logRateRejectReplaceAborted(ch.channel.id, "wait_error", len(sentCandles))
		return "canceled"
	}
	if ch.isRetired() || !p.isLiveEpochActive(epoch) {
		logRateRejectReplaceAborted(ch.channel.id, "channel_inactive", len(sentCandles))
		return "canceled"
	}
	p.noteRateRejectCandlesSubscribed(sentCandles)
	addCtx, addCancel := context.WithTimeout(context.Background(), sendLimit)
	defer addCancel()
	addStatus := p.sendRateRejectBatches(addCtx, ch, epoch, sentCandles, sentTrades)
	logRateRejectReplaceFinished(ch.channel.id, len(sentCandles), len(sentTrades), unsubStatus, addStatus)
	return p.resolveReplaceResult(ch, epoch, unsubStatus, addStatus)
}
