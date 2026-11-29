package tastytrade

import (
	"context"
	"time"
)

func (p *CandlePool) executeRateRejectPass(ch *pooledChannel, epoch uint64, candles, trades []string, sendLimit time.Duration) string {
	if p.rateReject.isReplace(ch) {
		return p.runRateRejectReplace(ch, epoch, candles, trades)
	}
	sendCtx, sendCancel := context.WithTimeout(context.Background(), sendLimit)
	defer sendCancel()
	return p.sendRateRejectBatches(sendCtx, ch, epoch, candles, trades)
}

func (p *CandlePool) runRateRejectPass(ch *pooledChannel, epoch uint64, attempt int) (string, bool) {
	sendLimit := p.rateReject.sendLimit()
	ctx, cancel := context.WithTimeout(context.Background(), rateRejectRetryDelay+sendLimit)
	defer cancel()
	if err := p.rateReject.wait(ctx, rateRejectRetryDelay); err != nil {
		logRateRejectAborted(ch.channel.id, attempt, "wait_error")
		return "canceled", true
	}
	if p.logRateRejectInactive(ch, epoch, attempt) {
		return "canceled", true
	}
	p.rateReject.clearAgain(ch)
	candles, trades := p.collectRateRejectTargets(ch)
	if len(candles) == 0 && len(trades) == 0 {
		logRateRejectNothingPending(ch.channel.id, attempt)
		return "empty", false
	}
	p.rateReject.markPassStarted(ch)
	result := p.executeRateRejectPass(ch, epoch, candles, trades, sendLimit)
	logRateRejectFinished(ch.channel.id, attempt, candles, trades, result, p.rateReject.isReplace(ch))
	if p.logRateRejectInactive(ch, epoch, attempt) || result == "canceled" {
		return result, true
	}
	return result, false
}
