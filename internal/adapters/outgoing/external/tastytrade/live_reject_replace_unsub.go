package tastytrade

import (
	"context"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func (p *CandlePool) unsubRateRejectBatches(ctx context.Context, ch *pooledChannel, epoch uint64, candles, trades []string) ([]string, []string, string) {
	res, err := p.historyLimiter.acquireChanges(ctx, 2*len(candles)+2*len(trades))
	if err != nil {
		p.logRateRejectQuotaFailed(ch, epoch, "remove_quota", candles, trades, err)
		return nil, nil, "quota_error"
	}
	defer res.release()
	if p.isRateRejectAborted(ctx, ch, epoch) {
		return nil, nil, p.abortedReplaceStatus(ch, epoch)
	}
	candles = p.filterPendingCandles(p.filterRateRejectLiveSymbols(ch, candles))
	trades = p.filterUnreceivedTrades(p.filterRateRejectLiveSymbols(ch, trades))
	if len(candles) == 0 && len(trades) == 0 {
		return nil, nil, "empty"
	}
	sentCandles, candleBusy, err := p.unsubRateRejectChunks(ctx, ch, epoch, candles, res, func(s []string) error {
		return ch.channel.unsubscribeHistoryBatch(s, domain.M1)
	})
	if err != nil {
		p.logRateRejectStepFailed(ch, epoch, "remove_candles", candles, err)
		return sentCandles, nil, p.abortedReplaceStatus(ch, epoch)
	}
	sentTrades, tradeBusy, err := p.unsubRateRejectChunks(ctx, ch, epoch, trades, res, func(s []string) error {
		return p.unsubRateRejectTradeChunk(ch, s)
	})
	if err != nil {
		p.logRateRejectStepFailed(ch, epoch, "remove_trades", trades, err)
		return sentCandles, sentTrades, p.abortedReplaceStatus(ch, epoch)
	}
	if candleBusy || tradeBusy {
		return sentCandles, sentTrades, "busy"
	}
	return sentCandles, sentTrades, "ok"
}
