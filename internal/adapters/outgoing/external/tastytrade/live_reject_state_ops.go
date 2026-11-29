package tastytrade

func (t *rateRejectTracker) pruneRetiredLocked() {
	for k := range t.states {
		if k.isRetired() {
			delete(t.states, k)
		}
	}
}

func (t *rateRejectTracker) begin(ch *pooledChannel) (int, bool, bool, bool) {
	now := t.now()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.states == nil {
		t.states = make(map[*pooledChannel]*rateRejectState)
	}
	t.pruneRetiredLocked()
	st := t.states[ch]
	if st == nil {
		st = &rateRejectState{}
		t.states[ch] = st
	}
	if !st.lastRejectAt.IsZero() && now.Sub(st.lastRejectAt) >= rateRejectResetAfter {
		st.attempts = 0
		st.exhaustedLogs = 0
	}
	st.lastRejectAt = now
	if st.pending {
		st.again = true
		return 0, false, false, false
	}
	if st.attempts >= rateRejectMaxAttempts {
		st.pending = true
		st.again = false
		logExhausted := st.exhaustedLogs == 0
		if logExhausted {
			st.exhaustedLogs++
		}
		return 0, false, true, logExhausted
	}
	st.pending = true
	st.again = false
	st.attempts++
	return st.attempts, true, false, false
}

func (t *rateRejectTracker) finish(ch *pooledChannel) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if st := t.states[ch]; st != nil {
		st.pending = false
		st.again = false
	}
	if ch.isRetired() {
		delete(t.states, ch)
	}
}
