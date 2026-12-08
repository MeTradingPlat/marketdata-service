package tastytrade

import (
	"context"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/rs/zerolog/log"
)

func (p *CandlePool) canHealSilent(now time.Time, limit int) bool {
	if limit <= 0 || !p.Connected() || !isRegularSessionET(now) {
		return false
	}
	age := p.LastLiveEventAge()
	return age > 0 && age <= liveDataSilenceThreshold
}

func (p *CandlePool) HealSilentSymbols(_ context.Context, now time.Time, limit int) int {
	if !p.canHealSilent(now, limit) {
		return 0
	}
	healed := 0
	for _, sym := range p.silentHealCandidates(now, limit) {
		if p.repairSilentSymbol(sym, now) {
			healed++
		}
	}
	return healed
}

func (p *CandlePool) repairSilentSymbol(symbol string, now time.Time) bool {
	oldCh := p.liveChannelFor(symbol)
	if oldCh == nil || p.hasLiveDispatch(symbol) {
		return false
	}
	p.registerDispatch(symbol, domain.M1, "live", func(ev rawCandleEvent) { p.handleLiveEvent(symbol, ev) })
	p.recordSilentRepair(symbol, now)
	log.Warn().Str("symbol", symbol).Str("mode", "dispatch").Int("old_channel", oldCh.channel.id).Int("new_channel", oldCh.channel.id).Msg("healed silent live symbol")
	return true
}
