package tastytrade

import (
	"context"

	"github.com/rs/zerolog/log"
)

func logRateRejectExhausted(channelID int) {
	log.Error().Int("channel", channelID).Int("attempts", rateRejectMaxAttempts).
		Msg("dxlink rate rejection retries exhausted")
}

func (t *rateRejectTracker) reopenRound(ch *pooledChannel) (int, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	st := t.states[ch]
	if st == nil {
		return 0, false
	}
	st.attempts = 1
	st.exhaustedLogs = 0
	st.again = false
	return st.attempts, true
}

func (p *CandlePool) waitRateRejectCooldown(ch *pooledChannel, epoch uint64) (int, bool) {
	if err := p.rateReject.wait(context.Background(), rateRejectResetAfter); err != nil {
		p.rateReject.finish(ch)
		return 0, false
	}
	if ch.isRetired() || !p.isLiveEpochActive(epoch) {
		p.rateReject.finish(ch)
		return 0, false
	}
	attempt, ok := p.rateReject.reopenRound(ch)
	if !ok {
		p.rateReject.finish(ch)
		return 0, false
	}
	return attempt, true
}

func (p *CandlePool) runRateRejectCooldown(ch *pooledChannel, epoch uint64) {
	if attempt, ok := p.waitRateRejectCooldown(ch, epoch); ok {
		p.runRateRejectRetry(ch, epoch, attempt)
	}
}
