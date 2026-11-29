package tastytrade

import (
	"testing"
	"time"
)

func (p *CandlePool) setRateRejectSendTimeout(d time.Duration) {
	p.rateReject.mu.Lock()
	p.rateReject.sendTimeout = d
	p.rateReject.mu.Unlock()
}

func (p *CandlePool) rateRejectPending(ch *pooledChannel) bool {
	p.rateReject.mu.Lock()
	defer p.rateReject.mu.Unlock()
	st := p.rateReject.states[ch]
	return st != nil && st.pending
}

func waitRateRejectIdle(t *testing.T, p *CandlePool, ch *pooledChannel) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !p.rateRejectPending(ch) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for rate reject retry to become idle")
}

func subMsgsContainSymbol(msgs []recordedSubMsg, sym string) bool {
	for _, msg := range msgs {
		for _, item := range msg.Add {
			if item.Symbol == sym {
				return true
			}
		}
	}
	return false
}
