package tastytrade

import "sync"

type liveTradeEntry struct {
	ch       *dxLinkChannel
	received bool
}

type liveTradeRegistry struct {
	mu      sync.RWMutex
	entries map[string]liveTradeEntry
}

func (r *liveTradeRegistry) register(symbol string, ch *dxLinkChannel) {
	r.mu.Lock()
	if r.entries == nil {
		r.entries = make(map[string]liveTradeEntry)
	}
	r.entries[symbol] = liveTradeEntry{ch: ch}
	r.mu.Unlock()
}

func (r *liveTradeRegistry) claimForRetry(symbol string, ch *dxLinkChannel) bool {
	if ch == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.entries == nil {
		r.entries = make(map[string]liveTradeEntry)
	}
	if entry, ok := r.entries[symbol]; ok && entry.ch != nil && entry.ch != ch {
		return false
	}
	r.entries[symbol] = liveTradeEntry{ch: ch}
	return true
}

func (r *liveTradeRegistry) markReceived(symbol string, ch *dxLinkChannel) {
	if ch == nil {
		return
	}
	r.mu.Lock()
	if entry, ok := r.entries[symbol]; ok && entry.ch == ch {
		entry.received = true
		r.entries[symbol] = entry
	}
	r.mu.Unlock()
}
