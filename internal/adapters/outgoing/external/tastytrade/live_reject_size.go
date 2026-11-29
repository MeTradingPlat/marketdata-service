package tastytrade

import "github.com/rs/zerolog/log"

func (t *rateRejectTracker) markPassStarted(ch *pooledChannel) {
	t.withState(ch, func(st *rateRejectState) { st.passStarted = true })
}

func (t *rateRejectTracker) markSizeReject(ch *pooledChannel) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	st := t.states[ch]
	if st == nil || !st.passStarted {
		return false
	}
	st.replace = true
	return true
}

func (t *rateRejectTracker) isReplace(ch *pooledChannel) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	st := t.states[ch]
	return st != nil && st.replace
}

func (p *CandlePool) handleChannelSizeReject(pc *pooledConnection, channelID int) {
	if pc == nil {
		return
	}
	ch := pc.channelByID(channelID)
	if ch == nil || !p.rateReject.markSizeReject(ch) {
		return
	}
	log.Error().Int("channel", channelID).Msg("dxlink subscription size rejected after retry")
	p.handleChannelRateReject(pc, channelID)
}
