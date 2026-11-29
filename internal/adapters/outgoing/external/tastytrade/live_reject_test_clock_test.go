package tastytrade

import (
	"context"
	"time"
)

func (p *CandlePool) setRateRejectClock(nowFn func() time.Time, waitFn func(context.Context, time.Duration) error) {
	p.rateReject.mu.Lock()
	p.rateReject.nowFn = nowFn
	p.rateReject.waitFn = waitFn
	p.rateReject.mu.Unlock()
}

func (p *CandlePool) setRateRejectChunkHook(fn func([]string)) {
	p.rateReject.mu.Lock()
	p.rateReject.onChunkFn = fn
	p.rateReject.mu.Unlock()
}

func (p *CandlePool) rateRejectAttempts(ch *pooledChannel) int {
	p.rateReject.mu.Lock()
	defer p.rateReject.mu.Unlock()
	if st := p.rateReject.states[ch]; st != nil {
		return st.attempts
	}
	return 0
}

func (p *CandlePool) rateRejectExhaustedLogs(ch *pooledChannel) int {
	p.rateReject.mu.Lock()
	defer p.rateReject.mu.Unlock()
	if st := p.rateReject.states[ch]; st != nil {
		return st.exhaustedLogs
	}
	return 0
}
