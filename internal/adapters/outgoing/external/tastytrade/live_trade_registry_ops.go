package tastytrade

func (r *liveTradeRegistry) hasReceived(symbol string) bool {
	r.mu.RLock()
	entry, ok := r.entries[symbol]
	r.mu.RUnlock()
	return ok && entry.received && entry.ch != nil && !entry.ch.retired.Load()
}

func (r *liveTradeRegistry) isChannel(symbol string, ch *dxLinkChannel) bool {
	if ch == nil {
		return false
	}
	r.mu.RLock()
	entry, ok := r.entries[symbol]
	r.mu.RUnlock()
	return ok && entry.ch == ch
}

func (r *liveTradeRegistry) forget(symbol string, ch *dxLinkChannel) {
	if ch == nil {
		return
	}
	r.mu.Lock()
	if entry, ok := r.entries[symbol]; ok && entry.ch == ch {
		delete(r.entries, symbol)
	}
	r.mu.Unlock()
}

func (r *liveTradeRegistry) reset() {
	r.mu.Lock()
	r.entries = nil
	r.mu.Unlock()
}
