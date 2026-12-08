package tastytrade

import "time"

const (
	silentHealSilenceAfter = 5 * time.Minute
	silentHealTradeWindow  = 5 * time.Minute
	silentHealMaxPerHour   = 3
	silentHealRateWindow   = time.Hour
)

func (p *CandlePool) isStaleWithActivity(symbol string, now time.Time) bool {
	p.activityMu.Lock()
	lastBar := p.lastNewBarAt[symbol]
	subAt := p.subscribedAt[symbol]
	lastTrade := p.lastTradeAt[symbol]
	p.activityMu.Unlock()
	if !lastBar.IsZero() {
		if now.Sub(lastBar) <= silentHealSilenceAfter {
			return false
		}
	} else if !subAt.IsZero() && now.Sub(subAt) <= silentHealSilenceAfter {
		return false
	}
	return !lastTrade.IsZero() && now.Sub(lastTrade) <= silentHealTradeWindow
}
