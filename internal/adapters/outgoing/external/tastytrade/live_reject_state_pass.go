package tastytrade

func (t *rateRejectTracker) withState(ch *pooledChannel, fn func(*rateRejectState)) {
	t.mu.Lock()
	if st := t.states[ch]; st != nil {
		fn(st)
	}
	t.mu.Unlock()
}

func (t *rateRejectTracker) clearAgain(ch *pooledChannel) {
	t.withState(ch, func(st *rateRejectState) { st.again = false })
}

func (t *rateRejectTracker) completePass(ch *pooledChannel, failed bool) (int, bool, bool, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	st := t.states[ch]
	if st == nil {
		return 0, false, false, false
	}
	if !failed && !st.again {
		st.pending = false
		return 0, false, false, false
	}
	st.again = false
	if st.attempts < rateRejectMaxAttempts {
		st.attempts++
		return st.attempts, true, false, false
	}
	logExhausted := st.exhaustedLogs == 0
	if logExhausted {
		st.exhaustedLogs++
	}
	return 0, false, true, logExhausted
}
