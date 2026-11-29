package tastytrade

import "time"

func (p *CandlePool) noteRateRejectCandlesSubscribed(candles []string) {
	now := time.Now()
	for _, sym := range candles {
		p.noteSubscribed(sym, now)
	}
}

func (p *CandlePool) filterUnreceivedTrades(trades []string) []string {
	out := make([]string, 0, len(trades))
	for _, sym := range trades {
		if !p.liveTrades.hasReceived(sym) {
			out = append(out, sym)
		}
	}
	return out
}

func (p *CandlePool) abortedReplaceStatus(ch *pooledChannel, epoch uint64) string {
	if ch.isRetired() || !p.isLiveEpochActive(epoch) {
		return "canceled"
	}
	return "error"
}

func (p *CandlePool) resolveReplaceResult(ch *pooledChannel, epoch uint64, unsubStatus, addStatus string) string {
	if addStatus == "canceled" {
		return p.abortedReplaceStatus(ch, epoch)
	}
	if (addStatus == "ok" || addStatus == "empty") && unsubStatus != "ok" {
		return unsubStatus
	}
	return addStatus
}
